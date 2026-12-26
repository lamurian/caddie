package harness

// The fit tables of the stand-in; their evidence is in testdata/history.

const goodTable = `requirements:
  - {text: "MSc in biostatistics", level: must, dealbreaker: true, status: met, evidence: "MSc Biostatistics"}
  - {text: "Leads analysis plans", level: must, dealbreaker: false, status: met,
     evidence: "Lead the statistical analysis plan"}
  - {text: "Survival analysis in R", level: must, dealbreaker: false, status: met,
     evidence: "Built a survival analysis pipeline in R"}
  - {text: "Python automation", level: must, dealbreaker: false, status: met,
     evidence: "Automated weekly dashboards with Python"}
  - {text: "French", level: desirable, dealbreaker: false, status: missing, evidence: ""}
needs:
  - {need: "visa sponsorship", kind: visa, importance: required, status: unknown, source: ""}
  - {need: "international school", kind: family, importance: required, status: unknown, source: ""}
`

const farTable = `requirements:
  - {text: "PhD in health economics", level: must, dealbreaker: true, status: missing, evidence: ""}
  - {text: "Ten years in health financing", level: must, dealbreaker: false, status: missing, evidence: ""}
  - {text: "Fluent French", level: must, dealbreaker: true, status: missing, evidence: ""}
`

const badTable = `requirements:
  - {text: "Medical degree and licence", level: must, dealbreaker: true, status: missing, evidence: ""}
  - {text: "Fluent Portuguese", level: must, dealbreaker: true, status: missing, evidence: ""}
  - {text: "Outbreak response in the field", level: must, dealbreaker: false, status: missing, evidence: ""}
`
