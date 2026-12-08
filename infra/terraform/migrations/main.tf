variable "project_id" { type = string }
variable "region" { type = string }
variable "image" { type = string }
variable "migrator_service_account" { type = string }
variable "direct_secret_ref" { type = string }

resource "google_cloud_run_v2_job" "migrate" {
  name                = "catioros-migrate"
  location            = var.region
  deletion_protection = true

  template {
    task_count = 1

    template {
      service_account = var.migrator_service_account
      max_retries     = 0
      timeout         = "300s"

      containers {
        image = var.image
        args  = ["migrate"]

        env {
          name = "DATABASE_URL"
          value_source {
            secret_key_ref {
              secret  = split(":", var.direct_secret_ref)[0]
              version = split(":", var.direct_secret_ref)[1]
            }
          }
        }
      }
    }
  }
}
