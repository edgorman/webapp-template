
resource "google_monitoring_notification_channel" "email" {
  for_each = toset(var.alert_notification_emails)

  project      = var.gcp_project_id
  display_name = "Email ${each.value} (${var.environment})"
  type         = "email"

  labels = {
    email_address = each.value
  }
}

locals {
  notification_channels = [for c in google_monitoring_notification_channel.email : c.id]

  service_names = { for name, service in google_cloud_run_v2_service.service : name => service.name }

  public_hosts = {
    for name, service in google_cloud_run_v2_service.service :
    name => trimprefix(service.uri, "https://") if var.services[name].public
  }

  request_count_alerts = merge([for name, service in local.service_names : {
    "${name}-5xx" = {
      service   = service
      filter    = "metric.label.response_code_class=\"5xx\""
      threshold = var.alert_error_count_threshold
      title     = "is returning 5xx responses"
      condition = "5xx responses in a 5 minute window"
      subject   = "serving 5xx responses"
      content   = <<-EOT
        `${service}` returned more than ${var.alert_error_count_threshold} server errors in five
        minutes. The handlers only answer 5xx when a repository call fails, so the Cloud Run logs for
        the current revision name the cause directly.
      EOT
    }
    "${name}-4xx" = {
      service   = service
      filter    = "metric.label.response_code_class=\"4xx\""
      threshold = var.alert_client_error_count_threshold
      title     = "is returning a spike of 4xx responses"
      condition = "4xx responses in a 5 minute window"
      subject   = "serving a spike of 4xx responses"
      content   = <<-EOT
        `${service}` returned more than ${var.alert_client_error_count_threshold} client errors in
        five minutes. Break the request count down by `response_code` in Metrics Explorer first: a
        wall of `401`s is someone trying tokens, `429`s are the rate limiter turning a caller away
        (see the separate rate limiting alert), and `404`s on paths the API does not serve are a
        scanner.
      EOT
    }
    "${name}-429" = {
      service   = service
      filter    = "metric.label.response_code=429"
      threshold = var.alert_rate_limited_count_threshold
      title     = "is rate limiting callers"
      condition = "429 responses in a 5 minute window"
      subject   = "rate limiting callers"
      content   = <<-EOT
        `${service}` refused more than ${var.alert_rate_limited_count_threshold} requests with `429`
        in five minutes, which is its rate limiter at work: someone is calling the API far faster
        than using the site would. The limiter already bounds each caller on each instance, so this
        is a notice rather than an outage. The request logs for the window show which paths and
        which client addresses the refused requests came from.
      EOT
    }
  }]...)
}

resource "google_monitoring_uptime_check_config" "health" {
  for_each = local.public_hosts

  project      = var.gcp_project_id
  display_name = "${local.service_names[each.key]} health"
  timeout      = "10s"
  period       = "900s"

  monitored_resource {
    type = "uptime_url"

    labels = {
      project_id = var.gcp_project_id
      host       = each.value
    }
  }

  http_check {
    path           = "/health"
    port           = 443
    use_ssl        = true
    validate_ssl   = true
    request_method = "GET"

    accepted_response_status_codes {
      status_class = "STATUS_CLASS_2XX"
    }
  }

  content_matchers {
    content = "\"status\":\"ok\""
    matcher = "CONTAINS_STRING"
  }
}

resource "google_monitoring_alert_policy" "uptime" {
  for_each = google_monitoring_uptime_check_config.health

  project      = var.gcp_project_id
  display_name = "${local.service_names[each.key]} is failing its health check"
  combiner     = "OR"

  conditions {
    display_name = "Uptime check failing"

    condition_threshold {
      filter = join(" AND ", [
        "metric.type=\"monitoring.googleapis.com/uptime_check/check_passed\"",
        "resource.type=\"uptime_url\"",
        "metric.label.check_id=\"${each.value.uptime_check_id}\"",
      ])

      comparison      = "COMPARISON_GT"
      threshold_value = 1
      duration        = "60s"

      aggregations {
        alignment_period     = "1200s"
        per_series_aligner   = "ALIGN_NEXT_OLDER"
        cross_series_reducer = "REDUCE_COUNT_FALSE"
        group_by_fields      = ["resource.label.host"]
      }

      trigger {
        count = 1
      }
    }
  }

  notification_channels = local.notification_channels

  documentation {
    subject   = "${local.service_names[each.key]} health check failing"
    mime_type = "text/markdown"
    content   = <<-EOT
      The uptime check against `https://${local.public_hosts[each.key]}/health` is failing from more
      than one region. Either the Cloud Run service is down or it is answering with something other
      than the `{"status":"ok",...}` body of the Debug Endpoint Contract.

      Start with the Cloud Run revision logs for `${local.service_names[each.key]}`: a failing deploy
      leaves the previous revision serving traffic, so a red check here usually means the running
      revision itself broke rather than that a deploy was rejected.
    EOT
  }

  alert_strategy {
    auto_close = "3600s"
  }
}

resource "google_monitoring_alert_policy" "request_count" {
  for_each = local.request_count_alerts

  project      = var.gcp_project_id
  display_name = "${each.value.service} ${each.value.title}"
  combiner     = "OR"

  conditions {
    display_name = each.value.condition

    condition_threshold {
      filter = join(" AND ", [
        "metric.type=\"run.googleapis.com/request_count\"",
        "resource.type=\"cloud_run_revision\"",
        "resource.label.service_name=\"${each.value.service}\"",
        each.value.filter,
      ])

      comparison      = "COMPARISON_GT"
      threshold_value = each.value.threshold
      duration        = "0s"

      aggregations {
        alignment_period     = "300s"
        per_series_aligner   = "ALIGN_DELTA"
        cross_series_reducer = "REDUCE_SUM"
        group_by_fields      = ["resource.label.service_name"]
      }

      trigger {
        count = 1
      }
    }
  }

  notification_channels = local.notification_channels

  documentation {
    subject   = "${each.value.service} ${each.value.subject}"
    mime_type = "text/markdown"
    content   = each.value.content
  }

  alert_strategy {
    auto_close = "3600s"
  }
}

resource "google_monitoring_alert_policy" "latency" {
  for_each = local.service_names

  project      = var.gcp_project_id
  display_name = "${each.value} is responding slowly"
  combiner     = "OR"

  conditions {
    display_name = "95th percentile request latency"

    condition_threshold {
      filter = join(" AND ", [
        "metric.type=\"run.googleapis.com/request_latencies\"",
        "resource.type=\"cloud_run_revision\"",
        "resource.label.service_name=\"${each.value}\"",
      ])

      comparison      = "COMPARISON_GT"
      threshold_value = var.alert_latency_threshold_ms
      duration        = "600s"

      aggregations {
        alignment_period     = "300s"
        per_series_aligner   = "ALIGN_PERCENTILE_95"
        cross_series_reducer = "REDUCE_MAX"
        group_by_fields      = ["resource.label.service_name"]
      }

      trigger {
        count = 1
      }
    }
  }

  notification_channels = local.notification_channels

  documentation {
    subject   = "${each.value} responding slowly"
    mime_type = "text/markdown"
    content   = <<-EOT
      The 95th percentile latency of `${each.value}` has been above
      ${var.alert_latency_threshold_ms}ms for ten minutes, which is longer than a cold start
      explains. Firestore queries are the likeliest thing here slow enough to account
      for it.
    EOT
  }

  alert_strategy {
    auto_close = "3600s"
  }
}

resource "google_monitoring_dashboard" "service" {
  for_each = local.service_names

  project = var.gcp_project_id
  dashboard_json = jsonencode({
    displayName = each.value
    mosaicLayout = {
      columns = 12
      tiles = [for i, widget in [
        {
          title = "Requests by response class"
          xyChart = {
            dataSets = [{
              plotType   = "STACKED_BAR"
              targetAxis = "Y1"
              timeSeriesQuery = {
                timeSeriesFilter = {
                  filter = join(" AND ", [
                    "metric.type=\"run.googleapis.com/request_count\"",
                    "resource.type=\"cloud_run_revision\"",
                    "resource.label.service_name=\"${each.value}\"",
                  ])
                  aggregation = {
                    alignmentPeriod    = "300s"
                    perSeriesAligner   = "ALIGN_DELTA"
                    crossSeriesReducer = "REDUCE_SUM"
                    groupByFields      = ["metric.label.response_code_class"]
                  }
                }
              }
            }]
          }
        },
        {
          title = "95th percentile latency (ms)"
          xyChart = {
            dataSets = [{
              plotType   = "LINE"
              targetAxis = "Y1"
              timeSeriesQuery = {
                timeSeriesFilter = {
                  filter = join(" AND ", [
                    "metric.type=\"run.googleapis.com/request_latencies\"",
                    "resource.type=\"cloud_run_revision\"",
                    "resource.label.service_name=\"${each.value}\"",
                  ])
                  aggregation = {
                    alignmentPeriod    = "300s"
                    perSeriesAligner   = "ALIGN_PERCENTILE_95"
                    crossSeriesReducer = "REDUCE_MAX"
                    groupByFields      = ["resource.label.service_name"]
                  }
                }
              }
            }]
            thresholds = [{ value = var.alert_latency_threshold_ms }]
          }
        },
        {
          title = "Instances"
          xyChart = {
            dataSets = [{
              plotType   = "STACKED_AREA"
              targetAxis = "Y1"
              timeSeriesQuery = {
                timeSeriesFilter = {
                  filter = join(" AND ", [
                    "metric.type=\"run.googleapis.com/container/instance_count\"",
                    "resource.type=\"cloud_run_revision\"",
                    "resource.label.service_name=\"${each.value}\"",
                  ])
                  aggregation = {
                    alignmentPeriod    = "300s"
                    perSeriesAligner   = "ALIGN_MAX"
                    crossSeriesReducer = "REDUCE_SUM"
                    groupByFields      = ["metric.label.state"]
                  }
                }
              }
            }]
          }
        },
        ] : merge(
        { width = 6, height = 4, widget = widget },
        { for k, v in { xPos = (i % 2) * 6, yPos = floor(i / 2) * 4 } : k => v if v != 0 },
      )]
    }
  })
}
