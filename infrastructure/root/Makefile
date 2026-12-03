.PHONY: help init

help: ## Shows the available commands
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf " %-20s %s\n", $$1, $$2}'

init: ## First-time bootstrap of the root project (local state, then migrated into GCS)
	@printf 'terraform {\n  backend "local" {}\n}\n' > backend_override.tf
	@terraform init -reconfigure
	@terraform apply -var-file=../config/root/terraform.tfvars
	@rm backend_override.tf
	@terraform init -migrate-state -force-copy -backend-config=../config/root/terraform.tfbackend
	@rm -f terraform.tfstate terraform.tfstate.backup
