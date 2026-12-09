locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # La API escucha en este puerto, igual que en Docker Compose.
  puerto = 8080
}
