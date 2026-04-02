# Busca de CEP com Race Condition

Sistema que busca o endereço mais rápido entre duas APIs distintas (BrasilAPI e ViaCEP), demonstrando o uso de Goroutines, Channels e Select em Go.

## Como Funciona

O programa faz requisições simultâneas para duas APIs de consulta de CEP:
- **BrasilAPI**: https://brasilapi.com.br/api/cep/v1/{cep}
- **ViaCEP**: http://viacep.com.br/ws/{cep}/json/

A primeira API que responder dentro de **1 segundo** tem sua resposta exibida. A resposta mais lenta é descartada automaticamente.

## Requisitos

- Go 1.25 ou superior
- Make (opcional, para usar o Makefile)

## Como Usar

### Usando o Makefile

O Makefile fornece uma forma conveniente de compilar e executar o programa.

#### Comando `make run`

O comando `make run` compila o programa (se necessário) e executa com um CEP específico:

```bash
make run CEP=01153000
```

**O que acontece:**
1. O Makefile verifica se o binário `cep-race` existe. Se não existir ou se o código fonte foi modificado, ele recompila automaticamente.
2. O programa é executado com o CEP fornecido.
3. O resultado mostra qual API respondeu primeiro e os dados do endereço.

**Exemplo de saída:**
```
API: ViaCEP

{
  "cep": "01153-000",
  "logradouro": "Rua Vitorino Carmilo",
  "complemento": "",
  "bairro": "Barra Funda",
  "localidade": "São Paulo",
  "uf": "SP",
  "estado": "São Paulo"
}
```

#### Outros comandos do Makefile

```bash
# Compilar o binário
make build

# Executar com o CEP do autor (91787862 - Porto Alegre)
make test

# Limpar arquivos compilados
make clean

# Mostrar todos os comandos disponíveis
make help
```

### Usando go run (sem Makefile)

Se preferir não usar o Makefile:

```bash
go run main.go 01153000
```

### Compilando e executando manualmente

```bash
# Compilar
go build -o cep-race main.go

# Executar
./cep-race 01153000
```

## Validação de CEP

O programa aceita CEPs com ou sem hífen:
- ✅ `01153000`
- ✅ `01153-000`
- ❌ `0115300` (erro: CEP deve ter 8 dígitos)
- ❌ `abcde` (erro: apenas números são aceitos)

## Timeout

Se nenhuma API responder dentro de **1 segundo**, o programa exibe:
```
Erro: Timeout - Nenhuma API respondeu dentro de 1 segundo
```

## Conceitos Demonstrados

- **Goroutines**: Execução concorrente das requisições HTTP
- **Channels**: Comunicação entre goroutines
- **Select**: Tratamento de race condition com timeout
- **Context**: Gerenciamento de cancelamento e timeout
- **net/http**: Cliente HTTP com suporte a context

## Estrutura do Projeto

```
.
├── go.mod          # Definição do módulo Go
├── main.go         # Código fonte principal
├── Makefile        # Comandos de build e execução
└── .gitignore      # Arquivos ignorados pelo Git
```

## Exemplos de Uso

```bash
# São Paulo
make run CEP=01153000

# Rio de Janeiro
make run CEP=20040002

# Belo Horizonte
make run CEP=30140071

# Porto Alegre (CEP do autor)
make test
```

## Notas

- A API vencedora varia a cada execução, dependendo da latência da rede
- O formato da resposta JSON depende de qual API respondeu primeiro
- BrasilAPI e ViaCEP retornam estruturas JSON diferentes
