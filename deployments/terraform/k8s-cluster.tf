resource "yandex_kubernetes_cluster" "default" {
  name       = "${var.app_name}-cluster"
  network_id = yandex_vpc_network.default.id

  master {
    master_location {
      zone      = yandex_vpc_subnet.default.zone
      subnet_id = yandex_vpc_subnet.default.id
    }
    public_ip          = true
    security_group_ids = [yandex_vpc_security_group.k8s.id]
  }

  service_account_id      = yandex_iam_service_account.k8s.id
  node_service_account_id = yandex_iam_service_account.k8s.id

  depends_on = [
    yandex_resourcemanager_folder_iam_member.k8s_clusters_agent,
    yandex_resourcemanager_folder_iam_member.k8s_vpc_public_admin,
    yandex_resourcemanager_folder_iam_member.k8s_images_puller,
  ]

  timeouts {
    create = "60m"
    update = "60m"
  }
}

resource "yandex_kubernetes_node_group" "default" {
  cluster_id = yandex_kubernetes_cluster.default.id
  name       = "${var.app_name}-nodes"

  instance_template {
    platform_id = "standard-v3"

    network_interface {
      nat        = true
      subnet_ids = [yandex_vpc_subnet.default.id]
    }

    resources {
      cores  = 2
      memory = 4
    }

    boot_disk {
      type = "network-hdd"
      size = 64
    }
  }

  scale_policy {
    fixed_scale {
      size = 2
    }
  }

  allocation_policy {
    location {
      zone = var.zone
    }
  }

  depends_on = [
    yandex_resourcemanager_folder_iam_member.k8s_clusters_agent,
    yandex_resourcemanager_folder_iam_member.k8s_images_puller,
  ]
}