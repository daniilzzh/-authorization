resource "yandex_vpc_security_group" "k8s" {
  name        = "${var.app_name}-k8s-sg"
  network_id  = yandex_vpc_network.default.id

  ingress {
    protocol          = "TCP"
    description       = "Healthcheck от балансировщика — обязательно для отказоустойчивости"
    predefined_target = "loadbalancer_healthchecks"
    from_port         = 0
    to_port           = 65535
  }

  ingress {
    protocol          = "ANY"
    description       = "Взаимодействие master-to-node и node-to-node внутри группы"
    predefined_target = "self_security_group"
    from_port         = 0
    to_port           = 65535
  }

  ingress {
    protocol       = "ANY"
    description    = "Pod-to-pod и service-to-service трафик"
    v4_cidr_blocks = [yandex_vpc_subnet.default.v4_cidr_blocks[0]]
    from_port      = 0
    to_port        = 65535
  }

  ingress {
    protocol       = "ICMP"
    description    = "Debug ICMP из внутренних подсетей"
    v4_cidr_blocks = ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"]
  }

  ingress {
    protocol       = "TCP"
    description    = "Внешний трафик на NodePort-диапазон (сюда попадает и наш сервис через Ingress)"
    v4_cidr_blocks = ["0.0.0.0/0"]
    from_port      = 30000
    to_port        = 32767
  }

  ingress {
    protocol       = "TCP"
    description    = "Доступ к Kubernetes API мастера снаружи (kubectl, helm)"
    v4_cidr_blocks = ["0.0.0.0/0"]  
    port           = 443
  }

  ingress {
    protocol       = "TCP"
    description    = "Доступ к Kubernetes API мастера снаружи, альтернативный порт"
    v4_cidr_blocks = ["0.0.0.0/0"]
    port           = 6443
}

  egress {
    protocol       = "ANY"
    description    = "Весь исходящий трафик — доступ к Container Registry, обновлениям и т.д."
    v4_cidr_blocks = ["0.0.0.0/0"]
    from_port      = 0
    to_port        = 65535
  }
}