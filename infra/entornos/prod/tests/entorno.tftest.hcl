mock_provider "aws" {
  # El simulador inventa texto al azar; el provider exige que una política sea JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  cuenta_id           = "123456789012"
  imagen_api_etiqueta = "0123456789abcdef0123456789abcdef01234567"
}

# Con el provider simulado, lo que AWS calcula al crear queda sin conocer en el plan, igual que en un
# entorno que se despliega por primera vez.
run "el_entorno_se_planea_desde_cero" {
  command = plan
}
