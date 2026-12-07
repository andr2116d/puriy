provider "aws" {
  region              = var.region
  allowed_account_ids = [var.cuenta_id]

  default_tags {
    tags = {
      Proyecto      = local.proyecto
      Entorno       = local.entorno
      GestionadoPor = "terraform"
    }
  }
}
