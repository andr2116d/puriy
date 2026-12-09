from checkov.common.models.enums import CheckCategories, CheckResult
from checkov.terraform.checks.data.base_check import BaseDataCheck

# Acciones que ponen o quitan etiquetas, en los servicios que usa Puriy.
VERBOS_DE_ETIQUETA = ("Tag", "Untag", "CreateTags", "DeleteTags", "AddTagsTo", "RemoveTagsFrom")


def _lista(valor):
    """Checkov entrega cada argumento envuelto en una lista; esto deja la lista de adentro."""
    while isinstance(valor, list) and len(valor) == 1 and isinstance(valor[0], list):
        valor = valor[0]
    return valor if isinstance(valor, list) else [valor]


def _etiqueta(accion):
    verbo = str(accion).split(":", 1)[-1]
    return verbo.startswith(VERBOS_DE_ETIQUETA)


def _no_toca_lo_de_otros(condiciones):
    """La declaración solo vale para algo que se está creando, sin etiqueta de entorno o del propio
    entorno. KMS revisa al crear la etiqueta que se le pone a la llave, así que ahí sirve la
    comparación con la etiqueta actual y no la condición Null."""
    for condicion in condiciones or []:
        prueba = _lista(condicion.get("test"))[0]
        variable = _lista(condicion.get("variable"))[0]
        valores = [str(v).lower() for v in _lista(condicion.get("values"))]
        if prueba == "Null" and variable == "aws:ResourceTag/Entorno" and valores == ["true"]:
            return True
        if prueba in ("StringEquals", "StringEqualsIfExists") and variable == "aws:ResourceTag/Entorno":
            return True
        if variable == "ec2:CreateAction":
            return True
    return False


class EtiquetarSinRecurso(BaseDataCheck):
    """Un permiso de etiquetar sin recurso deja que un entorno le ponga su etiqueta a lo de otro."""

    def __init__(self):
        super().__init__(
            name="Etiquetar sobre cualquier recurso exige que el recurso no tenga etiqueta de otro entorno",
            id="CKV_PURIY_1",
            categories=[CheckCategories.IAM],
            supported_data=["aws_iam_policy_document"],
        )

    def scan_data_conf(self, conf):
        for declaracion in conf.get("statement") or []:
            if not isinstance(declaracion, dict):
                continue
            efecto = _lista(declaracion.get("effect", ["Allow"]))[0]
            acciones = _lista(declaracion.get("actions", []))
            recursos = _lista(declaracion.get("resources", []))
            if efecto != "Allow" or "*" not in recursos or not any(_etiqueta(a) for a in acciones):
                continue
            if not _no_toca_lo_de_otros(declaracion.get("condition")):
                return CheckResult.FAILED
        return CheckResult.PASSED


check = EtiquetarSinRecurso()
