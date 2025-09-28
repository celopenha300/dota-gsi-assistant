# Guia de Build para Linux

Este guia específico para Linux complementa o README principal e fornece instruções detalhadas para buildar e executar o projeto no Linux.

## Pré-requisitos

### Verificar Go
```bash
go version
# Deve mostrar: go version go1.21+ linux/amd64
```

### Instalar Go (se necessário)
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install golang-go

# Arch Linux
sudo pacman -S go

# Fedora
sudo dnf install golang

# Ou baixar diretamente do site oficial
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

## Build Rápido

### 1. Baixar dependências
```bash
cd /home/cristal/Desktop/realtime-gsi
go mod download
```

### 2. Buildar o executável
```bash
# Build simples
go build -o bin/dota-gsi-server ./cmd/server

# Build com otimizações
go build -ldflags="-s -w" -o bin/dota-gsi-server ./cmd/server
```

### 3. Verificar o build
```bash
ls -la bin/
# Deve mostrar: dota-gsi-server (executável)

file bin/dota-gsi-server
# Deve mostrar: ELF 64-bit LSB executable
```

## Configuração

### 1. Criar arquivo de configuração (opcional)
```bash
cp .env.example .env
nano .env  # ou vim, code, etc.
```

### 2. Configurar variáveis de ambiente
```bash
# Para teste sem voz
export SERVER_PORT=3001

# Para usar com ElevenLabs
export ELEVENLABS_API_KEY="sua_chave_aqui"
export ELEVENLABS_VOICE_ID="seu_voice_id_aqui"
```

## Execução

### Executar o servidor
```bash
./bin/dota-gsi-server
```

### Executar em background
```bash
nohup ./bin/dota-gsi-server > server.log 2>&1 &
```

### Parar o servidor
```bash
pkill -f dota-gsi-server
```

## Configuração do Dota 2 no Linux

### Steam no Linux
```bash
# Caminho típico do Dota 2 no Linux
~/.steam/steam/steamapps/common/dota\ 2\ beta/game/dota/cfg/
```

### Criar arquivo GSI
```bash
# Navegar para o diretório
cd ~/.steam/steam/steamapps/common/dota\ 2\ beta/game/dota/cfg/

# Criar arquivo de configuração
nano gamestate_integration_realtime.cfg
```

### Conteúdo do arquivo GSI
```json
{
    "uri"               "http://localhost:3001/gsi"
    "timeout"           "5.0"
    "buffer"            "0.1"
    "throttle"          "0.1"
    "heartbeat"         "30.0"
    "data"
    {
        "provider"      "1"
        "map"           "1"
        "player"        "1"
        "hero"          "1"
        "abilities"     "1"
        "items"         "1"
    }
}
```

## Troubleshooting

### Problemas de Permissão
```bash
chmod +x bin/dota-gsi-server
```

### Porta em uso
```bash
# Verificar o que está usando a porta 3001
sudo netstat -tulpn | grep :3001
sudo lsof -i :3001

# Matar processo na porta
sudo fuser -k 3001/tcp
```

### Problemas de Audio (se usar voz)
```bash
# Instalar dependências de áudio
sudo apt install alsa-utils pulseaudio-utils

# Testar áudio
speaker-test -c 2
```

### Logs de Debug
```bash
# Executar com logs detalhados
./bin/dota-gsi-server 2>&1 | tee debug.log
```

## Performance no Linux

### Build otimizado para produção
```bash
CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o bin/dota-gsi-server ./cmd/server
```

### Executar com prioridade alta
```bash
sudo nice -n -10 ./bin/dota-gsi-server
```

### Monitorar recursos
```bash
# CPU e memória
htop

# Conexões de rede
watch -n 1 "netstat -an | grep :3001"
```

## Automatização

### Criar script de start
```bash
cat > start_server.sh << 'EOF'
#!/bin/bash
cd /home/cristal/Desktop/realtime-gsi
export SERVER_PORT=3001
./bin/dota-gsi-server
EOF

chmod +x start_server.sh
```

### Criar serviço systemd (opcional)
```bash
sudo nano /etc/systemd/system/dota-gsi.service
```

```ini
[Unit]
Description=Dota 2 GSI Server
After=network.target

[Service]
Type=simple
User=cristal
WorkingDirectory=/home/cristal/Desktop/realtime-gsi
ExecStart=/home/cristal/Desktop/realtime-gsi/bin/dota-gsi-server
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable dota-gsi
sudo systemctl start dota-gsi
```

## Status do Build

✅ **Go instalado**: go1.23.2 linux/amd64  
✅ **Dependências baixadas**: go mod download  
✅ **Build bem-sucedido**: bin/dota-gsi-server criado  
✅ **Execução testada**: Servidor inicia corretamente  
✅ **Configurações**: configs/ e .env.example prontos  

O projeto está **100% funcional** no Linux!
