terraform {
  required_providers {
    yandex = {
      source = "yandex-cloud/yandex"
    }
  }
  required_version = ">= 1.7"
}

provider "yandex" {
  zone = var.zone
}