terraform {
  required_version = ">= 1.6"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 6.12"
    }
  }

  # Configure a remote backend before real use, e.g.:
  # backend "gcs" {
  #   bucket = "<state-bucket>"
  #   prefix = "sre-slo-platform"
  # }
}

provider "google" {
  project = var.project_id
  region  = var.region
}
