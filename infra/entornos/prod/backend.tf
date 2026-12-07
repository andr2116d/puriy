terraform {
  backend "s3" {
    bucket       = "puriy-project-terraform-estado"
    key          = "entornos/prod/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}
