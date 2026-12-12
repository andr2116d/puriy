locals {
  arn_elasticache = "arn:aws:elasticache:${var.region}:${var.cuenta_id}"
  tipos_elasticache = [
    "cluster",
    "parametergroup",
    "replicationgroup",
    "serverlesscache",
    "snapshot",
    "subnetgroup",
    "user",
    "usergroup",
  ]
}

# AWS crea este rol la primera vez que alguien arma una caché. Se crea una sola vez aquí, así los
# despliegues no necesitan permiso para crear roles vinculados.
resource "aws_iam_service_linked_role" "elasticache" {
  aws_service_name = "elasticache.amazonaws.com"
}

data "aws_iam_policy_document" "lectura_cache" {
  #checkov:skip=CKV_AWS_356:las versiones del motor y los parámetros por defecto no aceptan un recurso
  statement {
    sid = "LeerLaCache"
    actions = [
      "elasticache:DescribeCacheClusters",
      "elasticache:DescribeCacheParameterGroups",
      "elasticache:DescribeCacheParameters",
      "elasticache:DescribeCacheSubnetGroups",
      "elasticache:DescribeReplicationGroups",
      "elasticache:DescribeServerlessCaches",
      "elasticache:DescribeUserGroups",
      "elasticache:DescribeUsers",
      "elasticache:ListTagsForResource",
    ]
    resources = [for tipo in local.tipos_elasticache : "${local.arn_elasticache}:${tipo}:${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerLoDeLaCacheQueNoSeLimitaPorRecurso"
    actions   = ["elasticache:DescribeCacheEngineVersions", "elasticache:DescribeEngineDefaultParameters"]
    resources = ["*"]
  }

  # Las contraseñas que Terraform inventa para sus secretos, como la de la caché, se piden en cada
  # plan; AWS no deja limitar el pedido por recurso porque todavía no guarda nada.
  statement {
    sid       = "InventarContrasenas"
    actions   = ["secretsmanager:GetRandomPassword"]
    resources = ["*"]
  }
}

data "aws_iam_policy_document" "escritura_cache" {
  for_each = local.ramas_por_entorno

  # Crear un grupo de replicación también pide permiso sobre el grupo de parámetros por defecto del
  # motor, que es de AWS y no se puede cambiar.
  statement {
    sid = "CacheDelEntorno"
    actions = [
      "elasticache:AddTagsToResource",
      "elasticache:CreateCacheParameterGroup",
      "elasticache:CreateCacheSubnetGroup",
      "elasticache:CreateReplicationGroup",
      "elasticache:CreateServerlessCache",
      "elasticache:CreateUser",
      "elasticache:CreateUserGroup",
      "elasticache:DeleteCacheParameterGroup",
      "elasticache:DeleteCacheSubnetGroup",
      "elasticache:DeleteReplicationGroup",
      "elasticache:DeleteServerlessCache",
      "elasticache:DeleteUser",
      "elasticache:DeleteUserGroup",
      "elasticache:ModifyCacheParameterGroup",
      "elasticache:ModifyCacheSubnetGroup",
      "elasticache:ModifyReplicationGroup",
      "elasticache:ModifyServerlessCache",
      "elasticache:ModifyUser",
      "elasticache:ModifyUserGroup",
      "elasticache:RemoveTagsFromResource",
    ]
    resources = concat(
      [for tipo in local.tipos_elasticache : "${local.arn_elasticache}:${tipo}:${local.proyecto}-${each.key}-*"],
      ["${local.arn_elasticache}:parametergroup:default.*"],
    )
  }

  # Al crear la caché, ElastiCache revisa el permiso sobre cualquier grupo de parámetros aunque use el
  # de AWS por defecto. Solo crear lo pide; el grupo de replicación sigue limitado por su nombre.
  statement {
    sid       = "CrearLaCacheConCualquierGrupoDeParametros"
    actions   = ["elasticache:CreateReplicationGroup"]
    resources = ["${local.arn_elasticache}:parametergroup:*"]
  }

  statement {
    sid       = "CifrarLaCacheDelEntorno"
    actions   = ["kms:CreateGrant", "kms:Decrypt", "kms:DescribeKey", "kms:GenerateDataKey"]
    resources = ["${local.arn_kms}:key/*"]

    # ElastiCache pide el grant de la llave a través del servicio de DAX, y AWS documenta los dos.
    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["dax.${var.region}.amazonaws.com", "elasticache.${var.region}.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }
}

resource "aws_iam_policy" "escritura_cache" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-cache-${each.key}"
  description = "Crea, cambia y borra la caché del entorno ${each.key}, sus grupos y sus usuarios, solo con su nombre."
  policy      = data.aws_iam_policy_document.escritura_cache[each.key].json

  tags = {
    Name = "${local.proyecto}-github-cache-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_cache" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_cache[each.key].arn
}
