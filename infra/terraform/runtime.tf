resource "google_cloud_run_v2_service" "app" {
  name                 = "catioros"
  location             = var.region
  deletion_protection  = true
  invoker_iam_disabled = true

  template {
    service_account                  = var.runtime_service_account
    max_instance_request_concurrency = 12

    scaling {
      min_instance_count = 0
      max_instance_count = 3
    }

    containers {
      image = var.image

      ports {
        container_port = 8080
      }

      startup_probe {
        http_get {
          path = "/healthz"
        }
      }

      dynamic "env" {
        for_each = {
          APP_URL               = var.app_url
          BOOTSTRAP_ADMIN_EMAIL = var.bootstrap_admin_email
          STORAGE_BUCKET        = var.storage_bucket
        }
        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = var.secret_refs
        content {
          name = env.key
          value_source {
            secret_key_ref {
              secret  = split(":", env.value)[0]
              version = split(":", env.value)[1]
            }
          }
        }
      }
    }
  }

  dynamic "traffic" {
    for_each = var.active_revision == "" ? [] : [var.active_revision]
    content {
      type     = "TRAFFIC_TARGET_ALLOCATION_TYPE_REVISION"
      revision = traffic.value
      percent  = 100
    }
  }

  traffic {
    type    = "TRAFFIC_TARGET_ALLOCATION_TYPE_LATEST"
    tag     = "candidate"
    percent = var.active_revision == "" ? 100 : 0
  }
}
