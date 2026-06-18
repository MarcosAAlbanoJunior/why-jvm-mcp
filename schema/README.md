# schema/ — o contrato de fronteira do split

A **única** superfície compartilhada entre o lado Java (produz) e este serviço de
análise em Go (consome): é o JSON que viaja pela rede no lugar do `.jfr`.

> Esta é uma **cópia vendorada** do contrato. O canônico vive no repositório
> [`why-jvm`](https://github.com/MarcosAAlbanoJunior/why-jvm); aqui ele existe para
> os testes rodarem self-contained e para documentar o que o serviço consome.

| Arquivo | O que é |
|---|---|
| [`incident-record.v1.json`](incident-record.v1.json) | JSON Schema (draft 2020-12) do `IncidentRecord`. |
| [`fixtures/incident-error.json`](fixtures/incident-error.json) | Exemplo `ERROR` (NullPointerException). |
| [`fixtures/incident-slow-gc.json`](fixtures/incident-slow-gc.json) | Exemplo `SLOW` dominado por pausa de GC + alocação. |
| [`fixtures/incident-slow-lock.json`](fixtures/incident-slow-lock.json) | Exemplo `SLOW` dominado por contenção de lock. |

## Versionamento

- O campo `schemaVersion` é `const: 1`. Java e Go validam por ele.
- **Mudança compatível** (campo novo opcional/nullable): mantém `v1`.
- **Mudança quebrada** (renomear/remover campo, apertar required): cria
  `incident-record.v2.json`, bumpa `schemaVersion`, e os dois lados negociam pela
  versão. Nunca edite a forma de uma versão já publicada.

## Revalidar as fixtures contra o schema

Com Node disponível:

```bash
npm install ajv@8 ajv-formats@3
node -e "import('ajv/dist/2020.js').then(async ({default:Ajv})=>{const af=(await import('ajv-formats')).default;const fs=await import('node:fs');const s=JSON.parse(fs.readFileSync('schema/incident-record.v1.json','utf8'));const ajv=new Ajv({allErrors:true,strict:false});af(ajv);const v=ajv.compile(s);for(const f of ['error','slow-gc','slow-lock']){const d=JSON.parse(fs.readFileSync('schema/fixtures/incident-'+f+'.json','utf8'));console.log((v(d)?'PASS ':'FAIL ')+f);if(!v(d))console.log(JSON.stringify(v.errors,null,2));}})"
```

Os testes Go (`go test ./...`) também carregam essas fixtures e validam o circuito
de ingest contra o mesmo contrato.
