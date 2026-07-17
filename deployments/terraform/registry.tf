resource "yandex_container_registry" "default" {
  name      = "myapp-registry"
  folder_id = var.folder_id
}

resource "yandex_container_repository" "app" {
  name = "${yandex_container_registry.default.id}/myapp"
}

output "registry_id" {
  value = yandex_container_registry.default.id
}