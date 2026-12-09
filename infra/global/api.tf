locals {
  arn_ecs = "arn:aws:ecs:${var.region}:${var.cuenta_id}"
  arn_elb = "arn:aws:elasticloadbalancing:${var.region}:${var.cuenta_id}"
  arn_acm = "arn:aws:acm:${var.region}:${var.cuenta_id}"

  # Prod usa la raíz de la zona; dev y qa, su propio subdominio.
  dominios = { for entorno in keys(local.ramas_por_entorno) : entorno => entorno == "prod" ? local.zona : "${entorno}.${local.zona}" }
}

data "aws_iam_policy_document" "lectura_api" {
  #checkov:skip=CKV_AWS_356:las acciones Describe del balanceador, DescribeTaskDefinition, listar las zonas y las listas de prefijos no aceptan un recurso
  statement {
    sid       = "LeerEcs"
    actions   = ["ecs:DescribeClusters", "ecs:DescribeServices", "ecs:ListTagsForResource"]
    resources = ["${local.arn_ecs}:cluster/${local.proyecto}-*", "${local.arn_ecs}:service/${local.proyecto}-*/*", "${local.arn_ecs}:task-definition/${local.proyecto}-*:*"]
  }

  # Terraform consulta los despliegues del servicio mientras espera que las tareas nuevas estén sanas.
  statement {
    sid     = "LeerLosDespliegues"
    actions = ["ecs:DescribeServiceDeployments", "ecs:DescribeServiceRevisions", "ecs:ListServiceDeployments"]
    resources = [
      "${local.arn_ecs}:service/${local.proyecto}-*/*",
      "${local.arn_ecs}:service-deployment/${local.proyecto}-*/*/*",
      "${local.arn_ecs}:service-revision/${local.proyecto}-*/*/*",
    ]
  }

  # AWS no deja limitar por recurso las acciones de esta declaración: o se dan sobre todo o no se dan.
  statement {
    sid = "LeerLoQueNoSeLimitaPorRecurso"
    actions = [
      "ec2:DescribeManagedPrefixLists",
      "ecs:DescribeTaskDefinition",
      "elasticloadbalancing:DescribeListenerAttributes",
      "elasticloadbalancing:DescribeListeners",
      "elasticloadbalancing:DescribeLoadBalancerAttributes",
      "elasticloadbalancing:DescribeLoadBalancers",
      "elasticloadbalancing:DescribeTags",
      "elasticloadbalancing:DescribeTargetGroupAttributes",
      "elasticloadbalancing:DescribeTargetGroups",
      "route53:ListHostedZones",
      "route53:ListHostedZonesByName",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "LeerListasDePrefijos"
    actions   = ["ec2:GetManagedPrefixListEntries"]
    resources = ["arn:aws:ec2:${var.region}:*:prefix-list/*"]
  }

  statement {
    sid       = "LeerCertificados"
    actions   = ["acm:DescribeCertificate", "acm:ListTagsForCertificate"]
    resources = ["${local.arn_acm}:certificate/*"]
  }

  statement {
    sid       = "LeerLaZona"
    actions   = ["route53:GetHostedZone", "route53:ListResourceRecordSets", "route53:ListTagsForResource"]
    resources = [aws_route53_zone.this.arn]
  }

  statement {
    sid       = "LeerElRepositorio"
    actions   = ["ecr:DescribeImages", "ecr:DescribeRepositories", "ecr:ListTagsForResource"]
    resources = [aws_ecr_repository.api.arn]
  }
}

#trivy:ignore:AWS-0342 solo se pasan los roles del entorno, y solo a las tareas de ECS
data "aws_iam_policy_document" "escritura_api" {
  for_each = local.ramas_por_entorno

  statement {
    sid       = "EcsClusterDelEntorno"
    actions   = ["ecs:CreateCluster", "ecs:DeleteCluster", "ecs:PutClusterCapacityProviders", "ecs:UpdateCluster", "ecs:UpdateClusterSettings"]
    resources = ["${local.arn_ecs}:cluster/${local.proyecto}-${each.key}"]
  }

  statement {
    sid       = "EcsServicioDelEntorno"
    actions   = ["ecs:CreateService", "ecs:DeleteService", "ecs:UpdateService"]
    resources = ["${local.arn_ecs}:service/${local.proyecto}-${each.key}/${local.proyecto}-${each.key}-*"]
  }

  # La tarea deja sus revisiones viejas sin borrar, porque borrarlas solo se puede dar sobre todas las
  # tareas de la cuenta, también las de otros entornos.
  statement {
    sid       = "EcsTareasDelEntorno"
    actions   = ["ecs:RegisterTaskDefinition"]
    resources = ["${local.arn_ecs}:task-definition/${local.proyecto}-${each.key}-*:*"]
  }

  statement {
    sid     = "EcsEtiquetasDelEntorno"
    actions = ["ecs:TagResource", "ecs:UntagResource"]
    resources = [
      "${local.arn_ecs}:cluster/${local.proyecto}-${each.key}",
      "${local.arn_ecs}:service/${local.proyecto}-${each.key}/${local.proyecto}-${each.key}-*",
      "${local.arn_ecs}:task-definition/${local.proyecto}-${each.key}-*:*",
    ]
  }

  statement {
    sid       = "PasarRolesALasTareasDeEcs"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["ecs-tasks.amazonaws.com"]
    }
  }

  statement {
    sid       = "BalanceadorInternoDelEntorno"
    actions   = ["elasticloadbalancing:CreateLoadBalancer"]
    resources = ["${local.arn_elb}:loadbalancer/app/${local.proyecto}-${each.key}-*/*"]

    condition {
      test     = "StringEquals"
      variable = "elasticloadbalancing:Scheme"
      values   = ["internal"]
    }
  }

  statement {
    sid = "BalanceadorDelEntorno"
    actions = [
      "elasticloadbalancing:AddTags",
      "elasticloadbalancing:CreateListener",
      "elasticloadbalancing:CreateTargetGroup",
      "elasticloadbalancing:DeleteListener",
      "elasticloadbalancing:DeleteLoadBalancer",
      "elasticloadbalancing:DeleteTargetGroup",
      "elasticloadbalancing:ModifyListener",
      "elasticloadbalancing:ModifyListenerAttributes",
      "elasticloadbalancing:ModifyLoadBalancerAttributes",
      "elasticloadbalancing:ModifyTargetGroup",
      "elasticloadbalancing:ModifyTargetGroupAttributes",
      "elasticloadbalancing:RemoveTags",
      "elasticloadbalancing:SetSecurityGroups",
      "elasticloadbalancing:SetSubnets",
    ]
    resources = [
      "${local.arn_elb}:loadbalancer/app/${local.proyecto}-${each.key}-*/*",
      "${local.arn_elb}:targetgroup/${local.proyecto}-${each.key}-*/*",
      "${local.arn_elb}:listener/app/${local.proyecto}-${each.key}-*/*/*",
    ]
  }

  # Pedir un certificado no se puede limitar por recurso, porque todavía no existe; sí por sus nombres
  # y su etiqueta.
  #checkov:skip=CKV_AWS_356:RequestCertificate no acepta un recurso; se limita por los nombres del dominio del entorno
  statement {
    sid       = "PedirCertificadosDelDominio"
    actions   = ["acm:RequestCertificate"]
    resources = ["*"]

    condition {
      test     = "ForAllValues:StringLike"
      variable = "acm:DomainNames"
      values   = [local.dominios[each.key], "*.${local.dominios[each.key]}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }

    dynamic "condition" {
      for_each = each.key == "prod" ? [true] : []

      content {
        test     = "ForAllValues:StringNotLike"
        variable = "acm:DomainNames"
        values   = flatten([for entorno, dominio in local.dominios : [dominio, "*.${dominio}"] if entorno != "prod"])
      }
    }
  }

  statement {
    sid       = "EtiquetarElCertificadoQueNace"
    actions   = ["acm:AddTagsToCertificate"]
    resources = ["${local.arn_acm}:certificate/*"]

    condition {
      test     = "Null"
      variable = "aws:ResourceTag/Entorno"
      values   = ["true"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "CertificadosDelEntorno"
    actions   = ["acm:AddTagsToCertificate", "acm:DeleteCertificate", "acm:RemoveTagsFromCertificate"]
    resources = ["${local.arn_acm}:certificate/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "RegistrosDelDominio"
    actions   = ["route53:ChangeResourceRecordSets"]
    resources = [aws_route53_zone.this.arn]

    condition {
      test     = "ForAllValues:StringLike"
      variable = "route53:ChangeResourceRecordSetsNormalizedRecordNames"
      values   = [local.dominios[each.key], "*.${local.dominios[each.key]}"]
    }

    condition {
      test     = "ForAllValues:StringEquals"
      variable = "route53:ChangeResourceRecordSetsRecordTypes"
      values   = ["A", "AAAA", "CNAME"]
    }

    dynamic "condition" {
      for_each = each.key == "prod" ? [true] : []

      content {
        test     = "ForAllValues:StringNotLike"
        variable = "route53:ChangeResourceRecordSetsNormalizedRecordNames"
        values   = flatten([for entorno, dominio in local.dominios : [dominio, "*.${dominio}"] if entorno != "prod"])
      }
    }
  }

  statement {
    sid       = "EsperarLosCambiosDeDns"
    actions   = ["route53:GetChange"]
    resources = ["arn:aws:route53:::change/*"]
  }

  # Solo dev construye y sube la imagen; qa y prod despliegan la que ya pasó por dev.
  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid       = "EntrarAEcr"
      actions   = ["ecr:GetAuthorizationToken"]
      resources = ["*"]
    }
  }

  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid = "SubirLaImagen"
      actions = [
        "ecr:BatchCheckLayerAvailability",
        "ecr:BatchGetImage",
        "ecr:CompleteLayerUpload",
        "ecr:InitiateLayerUpload",
        "ecr:PutImage",
        "ecr:UploadLayerPart",
      ]
      resources = [aws_ecr_repository.api.arn]
    }
  }
}

resource "aws_iam_policy" "lectura_api" {
  name        = "${local.proyecto}-github-leer-api"
  description = "Lectura de la API de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_api.json

  tags = {
    Name = "${local.proyecto}-github-leer-api"
  }
}

resource "aws_iam_policy" "escritura_api" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-api-${each.key}"
  description = "Crea, cambia y borra la API del entorno ${each.key}: ECS, el balanceador, su certificado y sus registros DNS."
  policy      = data.aws_iam_policy_document.escritura_api[each.key].json

  tags = {
    Name = "${local.proyecto}-github-api-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_api" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_api.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_api" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_api.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_api" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_api[each.key].arn
}
