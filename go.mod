// Servico de analise do split do why-jvm: recebe o IncidentRecord JSON que o lado
// Java extrai do JFR, persiste, roda o agente (tools MCP) e despacha o laudo.
module github.com/MarcosAAlbanoJunior/why-jvm-mcp

go 1.23
