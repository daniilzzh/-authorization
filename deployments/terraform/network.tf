resource "yandex_vpc_network" "default" {
  name = "${var.app_name}-network"
}

resource "yandex_vpc_subnet" "default" {
  name           = "${var.app_name}-subnet"
  zone           = var.zone
  network_id     = yandex_vpc_network.default.id
  v4_cidr_blocks = ["10.0.1.0/24"]
}