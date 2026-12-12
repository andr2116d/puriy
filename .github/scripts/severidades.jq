def severidades: [
  {clave: "CRITICAL", nombre: "Crítica"},
  {clave: "HIGH", nombre: "Alta"},
  {clave: "MEDIUM", nombre: "Media"},
  {clave: "LOW", nombre: "Baja"},
  {clave: "UNKNOWN", nombre: "Sin severidad"}
];

def grave: .Severity == "CRITICAL" or .Severity == "HIGH";
