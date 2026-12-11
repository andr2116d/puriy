locals {
  arn_ec2   = "arn:aws:ec2:${var.region}:${var.cuenta_id}"
  arn_kms   = "arn:aws:kms:${var.region}:${var.cuenta_id}"
  arn_logs  = "arn:aws:logs:${var.region}:${var.cuenta_id}"
  arn_iam   = "arn:aws:iam::${var.cuenta_id}"
  arn_dns   = "arn:aws:route53resolver:${var.region}:${var.cuenta_id}"
  tipos_ec2 = ["vpc", "subnet", "route-table", "internet-gateway", "elastic-ip", "natgateway", "network-acl", "security-group", "security-group-rule", "vpc-endpoint", "vpc-flow-log"]

  # Las acciones que crean algo nuevo en EC2; con ellas también se ponen las etiquetas al crear.
  creaciones_ec2 = [
    "ec2:AllocateAddress",
    "ec2:CreateFlowLogs",
    "ec2:CreateInternetGateway",
    "ec2:CreateNatGateway",
    "ec2:CreateNetworkAcl",
    "ec2:CreateRouteTable",
    "ec2:CreateSecurityGroup",
    "ec2:CreateSubnet",
    "ec2:CreateVpc",
    "ec2:CreateVpcEndpoint",
  ]

  # Abrir una regla crea la regla con su etiqueta, pero toca el grupo donde se abre, que ya debe ser
  # del entorno; por eso van aparte de las demás creaciones.
  reglas_ec2 = ["ec2:AuthorizeSecurityGroupEgress", "ec2:AuthorizeSecurityGroupIngress"]
}

data "aws_iam_policy_document" "lectura_red" {
  #checkov:skip=CKV_AWS_356:EC2 no deja limitar sus acciones Describe por recurso, ni KMS la de listar alias
  # EC2 no deja limitar las acciones Describe por recurso: o se dan sobre todo o no se dan.
  statement {
    sid = "DescribirLaRed"
    actions = [
      "ec2:DescribeAddresses",
      "ec2:DescribeAddressesAttribute",
      "ec2:DescribeFlowLogs",
      "ec2:DescribeInternetGateways",
      "ec2:DescribeNatGateways",
      "ec2:DescribeNetworkAcls",
      "ec2:DescribeNetworkInterfaces",
      "ec2:DescribePrefixLists",
      "ec2:DescribeRouteTables",
      "ec2:DescribeSecurityGroupRules",
      "ec2:DescribeSecurityGroups",
      "ec2:DescribeSubnets",
      "ec2:DescribeVpcAttribute",
      "ec2:DescribeVpcEndpointServices",
      "ec2:DescribeVpcEndpoints",
      "ec2:DescribeVpcs",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "LeerLlavesDeLaCuenta"
    actions   = ["kms:DescribeKey", "kms:GetKeyPolicy", "kms:GetKeyRotationStatus", "kms:ListResourceTags"]
    resources = ["${local.arn_kms}:key/*"]
  }

  # Listar los alias tampoco se puede limitar por recurso.
  statement {
    sid       = "ListarAliasDeLlaves"
    actions   = ["kms:ListAliases"]
    resources = ["*"]
  }

  statement {
    sid       = "LeerGruposDeLogs"
    actions   = ["logs:DescribeLogGroups", "logs:DescribeMetricFilters", "logs:ListTagsForResource"]
    resources = ["${local.arn_logs}:log-group:*"]
  }

  statement {
    sid       = "LeerRolesDelProyecto"
    actions   = ["iam:GetRole", "iam:GetRolePolicy", "iam:ListAttachedRolePolicies", "iam:ListRolePolicies"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-*"]
  }

  statement {
    sid = "LeerElFiltroDeDns"
    actions = [
      "route53resolver:GetFirewallConfig",
      "route53resolver:GetFirewallDomainList",
      "route53resolver:GetFirewallRuleGroup",
      "route53resolver:GetFirewallRuleGroupAssociation",
      "route53resolver:ListFirewallConfigs",
      "route53resolver:ListFirewallDomains",
      "route53resolver:ListFirewallRules",
      "route53resolver:ListTagsForResource",
    ]
    resources = ["${local.arn_dns}:firewall-*"]
  }
}

data "aws_iam_policy_document" "escritura_red" {
  #checkov:skip=CKV_AWS_356:EC2 revisa soltar una IP por su asociación sin un recurso concreto; solo lo tienen dev y qa
  for_each = local.ramas_por_entorno

  # Al destruir el entorno, Terraform suelta la IP fija del NAT por el ID de su asociación, y EC2
  # revisa ese permiso sin un recurso concreto, así que ninguna etiqueta lo limita. Para entonces el
  # NAT ya no existe y la llamada no suelta nada, pero igual pide el permiso. Solo lo tienen dev y
  # qa, que se destruyen; con él podrían soltar la IP de otro entorno, por eso prod no lo recibe.
  dynamic "statement" {
    for_each = each.key == "prod" ? [] : [true]

    content {
      sid       = "Ec2SoltarIpsAlDestruirElEntorno"
      actions   = ["ec2:DisassociateAddress"]
      resources = ["${local.arn_ec2}:*/*"]
    }
  }

  # Al borrar las subredes, Terraform borra las interfaces que Lambda dejó en ellas, que Lambda crea
  # sin las etiquetas del entorno. EC2 solo deja borrar una interfaz que nadie usa, así que no se
  # puede tumbar la de otro entorno en uso; igual solo lo tienen dev y qa.
  dynamic "statement" {
    for_each = each.key == "prod" ? [] : [true]

    content {
      sid       = "Ec2BorrarInterfacesDeLambdaAlDestruirElEntorno"
      actions   = ["ec2:DeleteNetworkInterface"]
      resources = ["${local.arn_ec2}:network-interface/*"]
    }
  }

  statement {
    sid       = "Ec2CrearLaVpcConSuEtiqueta"
    actions   = ["ec2:CreateVpc"]
    resources = ["${local.arn_ec2}:vpc/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  # Lo nuevo debe nacer con la etiqueta del entorno; la VPC, la subred o la tabla donde se crea las
  # cubre la declaración siguiente, que exige que ya sean del entorno.
  statement {
    sid       = "Ec2CrearPiezasConSuEtiqueta"
    actions   = local.creaciones_ec2
    resources = [for tipo in local.tipos_ec2 : "${local.arn_ec2}:${tipo}/*" if tipo != "vpc"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "Ec2CrearReglasConSuEtiqueta"
    actions   = local.reglas_ec2
    resources = ["${local.arn_ec2}:security-group-rule/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid = "Ec2CambiarLoDelEntorno"
    actions = concat(local.creaciones_ec2, local.reglas_ec2, [
      "ec2:AssociateRouteTable",
      "ec2:AttachInternetGateway",
      "ec2:CreateNetworkAclEntry",
      "ec2:CreateRoute",
      "ec2:CreateTags",
      "ec2:DeleteFlowLogs",
      "ec2:DeleteInternetGateway",
      "ec2:DeleteNatGateway",
      "ec2:DeleteNetworkAcl",
      "ec2:DeleteNetworkAclEntry",
      "ec2:DeleteRoute",
      "ec2:DeleteRouteTable",
      "ec2:DeleteSecurityGroup",
      "ec2:DeleteSubnet",
      "ec2:DeleteTags",
      "ec2:DeleteVpc",
      "ec2:DeleteVpcEndpoints",
      "ec2:DetachInternetGateway",
      "ec2:DisassociateAddress",
      "ec2:DisassociateRouteTable",
      "ec2:ModifySecurityGroupRules",
      "ec2:ModifySubnetAttribute",
      "ec2:ModifyVpcAttribute",
      "ec2:ModifyVpcEndpoint",
      "ec2:ReleaseAddress",
      "ec2:ReplaceNetworkAclAssociation",
      "ec2:ReplaceNetworkAclEntry",
      "ec2:ReplaceRoute",
      "ec2:RevokeSecurityGroupEgress",
      "ec2:RevokeSecurityGroupIngress",
      "ec2:UpdateSecurityGroupRuleDescriptionsIngress",
    ])
    resources = [for tipo in local.tipos_ec2 : "${local.arn_ec2}:${tipo}/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "Ec2EtiquetarAlCrear"
    actions   = ["ec2:CreateTags"]
    resources = [for tipo in local.tipos_ec2 : "${local.arn_ec2}:${tipo}/*"]

    condition {
      test     = "StringEquals"
      variable = "ec2:CreateAction"
      values   = [for accion in concat(local.creaciones_ec2, local.reglas_ec2) : trimprefix(accion, "ec2:")]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  # AWS crea el grupo de seguridad y la lista de control por defecto junto con la VPC, sin etiquetas.
  # Para cerrarlos hay que poder tocarlos antes de que tengan la del entorno; lo que ya tiene la
  # etiqueta de otro entorno sigue fuera de alcance.
  statement {
    sid = "Ec2CerrarLoQueAwsCreaPorDefecto"
    actions = [
      "ec2:CreateTags",
      "ec2:ReplaceNetworkAclAssociation",
      "ec2:RevokeSecurityGroupEgress",
      "ec2:RevokeSecurityGroupIngress",
    ]
    resources = ["${local.arn_ec2}:security-group/*", "${local.arn_ec2}:network-acl/*"]

    condition {
      test     = "StringEqualsIfExists"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

}

# Va aparte de EC2 porque una política administrada no puede pasar de 6144 caracteres.
#trivy:ignore:AWS-0342 los roles solo se pasan al registro del tráfico y con el prefijo del entorno
data "aws_iam_policy_document" "escritura_red_servicios" {
  for_each = local.ramas_por_entorno

  # Crear una llave no se puede limitar por recurso, porque todavía no existe; sí por su etiqueta.
  statement {
    sid       = "CrearLlavesConSuEtiqueta"
    actions   = ["kms:CreateKey"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  # Etiquetar al crear también se pide sobre todas las llaves. KMS revisa la etiqueta que la llave
  # ya tiene, así solo se etiquetan las de este entorno o las que no tienen ninguno: dev no puede
  # ponerle su etiqueta a la llave de prod ni a la del estado.
  statement {
    sid       = "EtiquetarLlavesSinTocarLasDeOtros"
    actions   = ["kms:TagResource"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }

    condition {
      test     = "StringEqualsIfExists"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid = "LlavesDelEntorno"
    actions = [
      "kms:CreateAlias",
      "kms:DeleteAlias",
      "kms:EnableKeyRotation",
      "kms:PutKeyPolicy",
      "kms:ScheduleKeyDeletion",
      "kms:TagResource",
      "kms:UntagResource",
      "kms:UpdateAlias",
      "kms:UpdateKeyDescription",
    ]
    resources = ["${local.arn_kms}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "AliasDelEntorno"
    actions   = ["kms:CreateAlias", "kms:DeleteAlias", "kms:UpdateAlias"]
    resources = ["${local.arn_kms}:alias/${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid = "LogsDelEntorno"
    actions = [
      "logs:AssociateKmsKey",
      "logs:CreateLogGroup",
      "logs:DeleteLogGroup",
      "logs:DeleteMetricFilter",
      "logs:DeleteRetentionPolicy",
      "logs:DisassociateKmsKey",
      "logs:PutMetricFilter",
      "logs:PutRetentionPolicy",
      "logs:TagResource",
      "logs:UntagResource",
    ]
    resources = ["${local.arn_logs}:log-group:/${local.proyecto}/${each.key}/*"]
  }

  statement {
    sid = "RolesDelEntorno"
    actions = [
      "iam:CreateRole",
      "iam:DeleteRole",
      "iam:DeleteRolePolicy",
      "iam:ListInstanceProfilesForRole",
      "iam:PutRolePolicy",
      "iam:TagRole",
      "iam:UntagRole",
      "iam:UpdateAssumeRolePolicy",
      "iam:UpdateRole",
      "iam:UpdateRoleDescription",
    ]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid       = "PasarRolesAlRegistroDeTrafico"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["vpc-flow-logs.amazonaws.com"]
    }
  }

  # Los ID del filtro de DNS los inventa AWS y no llevan el nombre del entorno, así que solo se pueden
  # limitar a la cuenta y la región.
  statement {
    sid = "FiltroDeDns"
    actions = [
      "route53resolver:AssociateFirewallRuleGroup",
      "route53resolver:CreateFirewallDomainList",
      "route53resolver:CreateFirewallRule",
      "route53resolver:CreateFirewallRuleGroup",
      "route53resolver:DeleteFirewallDomainList",
      "route53resolver:DeleteFirewallRule",
      "route53resolver:DeleteFirewallRuleGroup",
      "route53resolver:DisassociateFirewallRuleGroup",
      "route53resolver:TagResource",
      "route53resolver:UntagResource",
      "route53resolver:UpdateFirewallConfig",
      "route53resolver:UpdateFirewallDomains",
      "route53resolver:UpdateFirewallRule",
      "route53resolver:UpdateFirewallRuleGroupAssociation",
    ]
    resources = ["${local.arn_dns}:firewall-*"]
  }
}

resource "aws_iam_policy" "escritura_red" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-red-${each.key}"
  description = "Crea, cambia y borra la VPC del entorno ${each.key} y sus piezas, solo las que llevan su etiqueta."
  policy      = data.aws_iam_policy_document.escritura_red[each.key].json

  tags = {
    Name = "${local.proyecto}-github-red-${each.key}"
  }
}

resource "aws_iam_policy" "escritura_red_servicios" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-red-servicios-${each.key}"
  description = "Llaves, logs, roles y filtro de DNS de la red del entorno ${each.key}, solo con su etiqueta o su prefijo."
  policy      = data.aws_iam_policy_document.escritura_red_servicios[each.key].json

  tags = {
    Name = "${local.proyecto}-github-red-servicios-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_red" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_red[each.key].arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_red_servicios" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_red_servicios[each.key].arn
}
