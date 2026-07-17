output "k8s_cluster_id" {
  value = yandex_kubernetes_cluster.default.id
}

output "k8s_external_endpoint" {
  value = yandex_kubernetes_cluster.default.master[0].external_v4_endpoint
}