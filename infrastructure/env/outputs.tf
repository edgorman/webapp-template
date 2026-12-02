output "service_urls" {
  description = "URL of each Cloud Run service, which only the Worker may invoke"
  value       = { for name, service in google_cloud_run_v2_service.service : name => service.uri }
}

output "firestore_database" {
  description = "This environment's Firestore database id"
  value       = var.environment
}

output "uptime_check_ids" {
  description = "Id of the uptime check polling each service's /health endpoint"
  value       = { for name, check in google_monitoring_uptime_check_config.health : name => check.uptime_check_id }
}

output "alert_policy_names" {
  description = "Full resource names of the monitoring alert policies watching the services"
  value = merge(
    { for name, policy in google_monitoring_alert_policy.uptime : "${name}-uptime" => policy.name },
    { for name, policy in google_monitoring_alert_policy.latency : "${name}-latency" => policy.name },
    { for key, policy in google_monitoring_alert_policy.request_count : key => policy.name },
  )
}
