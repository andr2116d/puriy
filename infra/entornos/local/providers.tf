# El endpoint y las credenciales de prueba vienen de Docker Compose (AWS_ENDPOINT_URL y AWS_ACCESS_KEY_ID).
provider "aws" {
  region                      = var.region
  s3_use_path_style           = true
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  default_tags {
    tags = {
      Proyecto      = local.proyecto
      Entorno       = local.entorno
      GestionadoPor = "terraform"
    }
  }
}
