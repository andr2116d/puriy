resource "aws_security_group" "balanceador" {
  name        = "${local.nombre}-api-balanceador"
  description = "Entrada HTTPS al balanceador de la API solo desde los grupos permitidos."
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.nombre}-api-balanceador"
  }
}

resource "aws_vpc_security_group_ingress_rule" "balanceador" {
  for_each = var.grupos_permitidos_ids

  security_group_id            = aws_security_group.balanceador.id
  description                  = "HTTPS desde un grupo permitido."
  ip_protocol                  = "tcp"
  from_port                    = 443
  to_port                      = 443
  referenced_security_group_id = each.value

  tags = {
    Name = "${local.nombre}-api-balanceador-${each.value}"
  }
}

resource "aws_vpc_security_group_egress_rule" "balanceador" {
  security_group_id            = aws_security_group.balanceador.id
  description                  = "La API en las tareas."
  ip_protocol                  = "tcp"
  from_port                    = local.puerto
  to_port                      = local.puerto
  referenced_security_group_id = aws_security_group.tareas.id

  tags = {
    Name = "${local.nombre}-api-balanceador-tareas"
  }
}

resource "aws_lb" "this" {
  #checkov:skip=CKV_AWS_91:el balanceador es interno y solo CloudFront llega a él; cada pedido ya queda en los registros del WAF de CloudFront
  #checkov:skip=CKV2_AWS_28:el WAF está en CloudFront, la única entrada al balanceador
  #checkov:skip=CKV_AWS_150:la protección contra borrado se decide por entorno con una variable: prod la activa, y dev y qa la apagan para poder rehacerse
  name                       = "${local.nombre}-api"
  internal                   = true
  load_balancer_type         = "application"
  subnets                    = var.subred_ids
  security_groups            = [aws_security_group.balanceador.id]
  drop_invalid_header_fields = true
  enable_deletion_protection = var.proteccion_borrado_habilitada

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_acm_certificate" "this" {
  domain_name       = var.dominio
  validation_method = "DNS"

  tags = {
    Name = var.dominio
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_route53_record" "validacion" {
  zone_id         = var.zona_id
  name            = one(aws_acm_certificate.this.domain_validation_options).resource_record_name
  type            = one(aws_acm_certificate.this.domain_validation_options).resource_record_type
  records         = [one(aws_acm_certificate.this.domain_validation_options).resource_record_value]
  ttl             = 300
  allow_overwrite = true
}

resource "aws_acm_certificate_validation" "this" {
  certificate_arn         = aws_acm_certificate.this.arn
  validation_record_fqdns = [aws_route53_record.validacion.fqdn]
}

resource "aws_lb_target_group" "this" {
  #checkov:skip=CKV_AWS_378:entre el balanceador y la tarea el tráfico no sale de las subredes privadas, y la tarea solo acepta al balanceador
  name                 = "${local.nombre}-api"
  vpc_id               = var.vpc_id
  target_type          = "ip"
  protocol             = "HTTP"
  port                 = local.puerto
  deregistration_delay = 30

  health_check {
    path                = "/api/salud"
    matcher             = "200"
    interval            = 15
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_lb_listener" "this" {
  load_balancer_arn = aws_lb.this.arn
  port              = 443
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS13-1-2-2021-06"
  certificate_arn   = aws_acm_certificate_validation.this.certificate_arn

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.this.arn
  }

  tags = {
    Name = "${local.nombre}-api"
  }
}
