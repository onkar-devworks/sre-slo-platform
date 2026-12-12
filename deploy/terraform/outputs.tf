output "cluster_name" {
  value = google_container_cluster.autopilot.name
}

output "image_repository" {
  description = "Push images here; use as the Helm chart's image.repository."
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.images.repository_id}/catalog-api"
}

output "workload_identity_provider" {
  description = "Set as the GCP_WIF_PROVIDER secret for the deploy workflow."
  value       = google_iam_workload_identity_pool_provider.github.name
}

output "deployer_service_account" {
  description = "Set as the GCP_DEPLOYER_SA secret for the deploy workflow."
  value       = google_service_account.deployer.email
}
