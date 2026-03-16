# ChatTerminalGo

Um aplicativo de chat simples para terminal (cliente e servidor) feito em Go. A comunicação de rede é feita utilizando chamadas de sistema (`syscall`) para manipulação de sockets em baixo nível.

## Como usar

Certifique-se de ter o Go instalado. Você precisará de dois terminais abertos: um para rodar o servidor e outro (ou mais) para os clientes.

### 1. Iniciando o Servidor
No primeiro terminal, inicie o servidor definindo o IP e a porta:
` ` `bash
go run main.go -mode=server -ip=127.0.0.1 -port=8080
` ` `

### 2. Conectando um Cliente
No segundo terminal, conecte-se informando o seu nome de usuário:
` ` `bash
go run main.go -mode=client -ip=127.0.0.1 -port=8080 -name=MeuUsuario
` ` `

## Opções (Flags)

A aplicação aceita os seguintes parâmetros de linha de comando:

* `-mode`: Define o comportamento da aplicação. Valores aceitos: `server` ou `client` (padrão: `server`).
* `-ip`: O endereço IP para o servidor escutar ou para o cliente se conectar (padrão: `0.0.0.0`).
* `-port`: A porta de conexão (padrão: `8080`).
* `-name`: O seu nome de usuário que aparecerá nas mensagens do chat (padrão: `myUsername`).
