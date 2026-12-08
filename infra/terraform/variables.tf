variable "project_id" { type = string }
variable "region" { type = string }
variable "image" { type = string }
variable "runtime_service_account" { type = string }
variable "app_url" { type = string }
variable "storage_bucket" { type = string }
variable "bootstrap_admin_email" { type = string }

variable "active_revision" {
  type    = string
  default = ""
}

variable "secret_refs" {
  type = object({
    DATABASE_URL         = string
    GOOGLE_CLIENT_ID     = string
    GOOGLE_CLIENT_SECRET = string
  })
}
