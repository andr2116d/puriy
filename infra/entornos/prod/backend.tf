terraform {
  backend "s3" {
    bucket       = "puriy-project-terraform-estado"
    key          = "entornos/prod/terraform.tfstate"
    region       = "sa-east-1"
    encrypt      = true
    use_lockfile = true
  }
}
