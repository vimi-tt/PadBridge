# PadBridge

**PadBridge** é uma aplicação desktop **exclusiva para Linux** que faz a ponte entre controles genéricos DirectInput/HID e as APIs **XInput (Xbox 360)** e **SDL2 Gamepad**. Ele detecta controles conectados no kernel Linux, analisa o executável do jogo (Windows PE rodando via Wine/Proton ou nativo Linux), permite testar eixos e botões em tempo real e injeta as DLLs e configurações necessárias com um clique — com reversão limpa.

> [!IMPORTANT]
> **Plataforma suportada:** Atualmente o PadBridge funciona **apenas em Linux** (`linux/amd64`). A leitura de hardware usa `/dev/input/js*`, atributos do `sysfs` (`/sys/class/input/js*/device/id/`) e chamadas `ioctl` (`JSIOCGAXES` / `JSIOCGBUTTONS`) implementadas em [internal/gamepad/linux.go](internal/gamepad/linux.go). Não há suporte nativo para Windows ou macOS nesta versão.

---

## Como funciona

1. **Detecção de controles (`/dev/input/js*`)**
   - Lista os dispositivos em `/dev/input/js*`, lê nome, `VID:PID`, `bustype` e `version` em `/sys/class/input/js*/device/id/` e calcula o **SDL2 GUID** oficial.
   - Inclui **Monitor em tempo real** (`Testar controle`) para visualizar a posição dos analógicos e o estado dos botões ao vivo.

2. **Inspeção do jogo alvo**
   - Ao selecionar um `.exe` ou pasta do jogo, [internal/pe/inspector.go](internal/pe/inspector.go) analisa o cabeçalho PE para identificar se é **Windows PE (`x86` ou `x64`)** ou **Linux nativo**, lista as DLLs de entrada importadas (`xinput1_3.dll`, `xinput1_4.dll`, `xinput9_1_0.dll`, `dinput8.dll`, `xinput.dll`) e verifica pastas de anti-cheat (`EasyAntiCheat`, `BattlEye`, `EasyAntiCheat_EOS`, `BEService`).

3. **Aplicação do Bridge (`Aplicar bridge`)**
   - **Jogos Windows (Wine/Proton):** copia a DLL wrapper `xinput1_3.dll` compatível com a arquitetura (`x86` ou `x64`), gera o `x360ce.ini` com o perfil de mapeamento escolhido e cria o script `play_padbridge.sh` com `WINEDLLOVERRIDES` e `SDL_GAMECONTROLLERCONFIG`.
   - **Jogos Linux nativos:** gera a string `SDL_GAMECONTROLLERCONFIG` pronta para copiar e usar nas opções de inicialização do jogo ou do Steam/Heroic/Lutris.
   - Salva um manifesto oculto `.padbridge.json` na pasta do jogo para rastrear os arquivos criados.

4. **Reversão limpa (`Reverter arquivos`)**
   - Lê `.padbridge.json` e remove apenas os arquivos injetados pelo PadBridge, após confirmação em diálogo.

---

## Opções de mapeamento (`assets/profiles.json`)

Na interface você pode deixar em **Automático (padrão)** ou escolher manualmente um dos perfis embutidos em [assets/profiles.json](assets/profiles.json):

| Perfil | VID:PID | Observação |
|---|---|---|
| Logitech F310 / F510 / F710 (XInput Mode) | `046d:c21f` | Gatilhos em eixos (`a4`/`a5`) e botões (`b6`/`b7`) |
| Logitech F310 / F510 / F710 (DirectInput Mode) | `046d:c216` | Layout DirectInput clássico |
| 8BitDo Pro 2 / SN30 Pro+ | `2dc8:9025` | Mapeamento completo com gatilhos analógicos |
| Xbox 360 Controller (Wired) | `045e:028e` | Gatilhos em `a2`/`a5` |
| Xbox One Controller (Bluetooth) | `045e:02fd` | Gatilhos em `a2`/`a5` |
| DualShock 4 (Wired/Bluetooth) | `054c:05c4` | D-Pad via hat (`h0.1`, `h0.2`, `h0.4`, `h0.8`) |
| DualSense (PS5 Controller) | `054c:0ce6` | D-Pad via hat (`h0.1`, `h0.2`, `h0.4`, `h0.8`) |
| Nintendo Switch Pro Controller | `057e:2009` | Layout padrão |
| Generic Dual Analog (DirectInput Standard) | `*` | Fallback universal para controles genéricos (ex.: `0079:0006`) |

---

## Aviso importante: DLLs do x360ce (placeholders)

Os arquivos [assets/x86/xinput1_3.dll](assets/x86/xinput1_3.dll) e [assets/x64/xinput1_3.dll](assets/x64/xinput1_3.dll) no repositório são **placeholders de 0 bytes**. O PadBridge bloqueia a injeção em jogos Windows PE enquanto essas DLLs não forem substituídas pelas versões reais:

1. Baixe a release oficial em: <https://github.com/x360ce/x360ce/releases>
2. Extraia `xinput1_3.dll` (32-bit) → `assets/x86/xinput1_3.dll`
3. Extraia `xinput1_3.dll` (64-bit) → `assets/x64/xinput1_3.dll`
4. Recompile o binário e gere o AppImage novamente.

---

## Compilação e execução (Linux)

### Dependências de build (Ubuntu/Debian)
```bash
sudo apt-get install -y golang-go libwebkit2gtk-4.0-dev libgtk-3-dev wget
```

### Compilar binário com Wails
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
wails build -clean -ldflags="-s -w"
```
Saída: `build/bin/padbridge`

### Gerar AppImage
```bash
chmod +x build-appimage.sh
./build-appimage.sh
```
Saída: `build/PadBridge-x86_64.AppImage`

### Testes
```bash
go test -v ./internal/...
```

---

## Estrutura do projeto

```text
PadBridge/
├── main.go                     # Entrypoint Wails e bindings Go -> JS
├── wails.json                  # Configuração do projeto Wails
├── DESIGN.md                   # Especificação Material 3 Expressive (pt-BR)
├── padbridge.svg               # Ícone vetorial do aplicativo
├── padbridge.desktop           # Entrada .desktop para Linux
├── build-appimage.sh / AppRun  # Empacotamento AppImage
├── assets/
│   ├── profiles.json           # Perfis de mapeamento por VID:PID
│   ├── x86/xinput1_3.dll       # Wrapper XInput 32-bit (substituir placeholder)
│   └── x64/xinput1_3.dll       # Wrapper XInput 64-bit (substituir placeholder)
├── frontend/
│   ├── index.html              # Interface em pt-BR + diálogo e snackbar
│   ├── tokens.css              # Tokens de cor, forma, tipografia e movimento M3
│   ├── style.css               # Layout adaptativo (Compact / Medium / Expanded)
│   ├── main.js                 # Lógica de UI, monitor ao vivo e chamadas Wails
│   ├── padbridge.svg           # Favicon da interface
│   └── wailsjs/                # Bindings JS/TS gerados pelo Wails
└── internal/
    ├── gamepad/                # Scan /dev/input/js*, sysfs, SDL2 GUID e testes
    ├── pe/                     # Inspeção PE (x86/x64), imports e anti-cheat
    └── injector/               # Injeção de DLL, x360ce.ini, play_padbridge.sh e revert
```

---

## Solução de problemas

| Problema | Solução |
|---|---|
| Nenhum controle aparece ou erro de permissão em `/dev/input/js*` | Adicione seu usuário ao grupo `input` (`sudo usermod -a -G input $USER`) e faça login novamente |
| `DLL placeholder detected` ao aplicar bridge | Substitua os arquivos em `assets/x86/` e `assets/x64/` pelas DLLs reais do `x360ce` e recompile |
| AppImage não abre em distros recentes | Instale `libfuse2` (`sudo apt install libfuse2`) ou execute com `--appimage-extract-and-run` |
| Jogo com anti-cheat | Jogos com `EasyAntiCheat` ou `BattlEye` podem bloquear DLLs locais ou gerar risco de banimento; use por sua conta e risco |
