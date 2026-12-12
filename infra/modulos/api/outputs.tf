output "balanceador_arn" {
  description = "Balanceador interno de la API, que CloudFront usa como origen privado."
  value       = aws_lb.this.arn
}

output "certificado_domain_name" {
  description = "Nombre que CloudFront debe usar para llamar al balanceador, el mismo de su certificado."
  value       = aws_acm_certificate.this.domain_name
}

output "grupo_seguridad_balanceador_id" {
  description = "Grupo de seguridad del balanceador."
  value       = aws_security_group.balanceador.id
}

output "grupo_seguridad_tareas_id" {
  description = "Grupo de seguridad de las tareas, el que se agrega a los grupos permitidos de la base cuando la API la use."
  value       = aws_security_group.tareas.id
}

output "rol_tarea_name" {
  description = "Rol que asume la API, donde se agregan los permisos que su código necesita."
  value       = aws_iam_role.tarea.name
}

output "ecs_cluster_name" {
  description = "Clúster de ECS de la API."
  value       = aws_ecs_cluster.this.name
}

output "ecs_service_name" {
  description = "Servicio de ECS de la API, al que el autoescalado le cambia la cantidad de tareas."
  value       = aws_ecs_service.this.name
}

output "ecs_service_trabajador_name" {
  description = "Nombre del servicio de ECS del trabajador del núcleo, para sus alarmas y tableros."
  value       = aws_ecs_service.trabajador.name
}

output "rol_trabajador_name" {
  description = "Nombre del rol de la tarea del trabajador, por si una historia necesita darle otro permiso."
  value       = aws_iam_role.trabajador.name
}

output "grupo_logs_name" {
  description = "Grupo de logs de CloudWatch donde escribe la API, para vigilar sus mensajes de error."
  value       = aws_cloudwatch_log_group.this.name
}