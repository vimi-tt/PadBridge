# DESIGN.md — PadBridge

Sistema de design do PadBridge (Wails + Go) seguindo **Material 3 Expressive**.
Tema escuro como padrão. Idioma da interface: pt-BR.

---

## 1. Princípios

1. **Expressivo, mas funcional.** Formas variadas, cor tonal e movimento com mola dão personalidade; nunca atrapalham a tarefa (escolher controle, escolher jogo, aplicar ação).
2. **Hierarquia por forma e cor, não por borda.** Superfícies tonais substituem contornos. Borda só em estados vazios (tracejada) e foco.
3. **Uma ação primária por tela.** O botão "preenchido" mais saturado é sempre o próximo passo lógico.
4. **Estado sempre visível.** Controle conectado, jogo selecionado e resultado das ações têm feedback imediato.
5. **Adaptativo.** O layout preenche a janela do Wails e muda por classe de tamanho; nada de coluna fixa centralizada.

---

## 2. Layout e janela

### Problema atual
A interface aparece como uma coluna de ~520×660 centralizada em um viewport maior. Causas prováveis (verificar nesta ordem):

- `#app`/`body` com `width: 520px; height: 660px; margin: 0 auto` ou `max-width` + `margin: auto`.
- `body { display: flex; justify-content: center; }`.
- Em `wails dev` aberto no navegador (localhost:34115) o viewport é livre, então a largura fixa fica evidente. No app nativo, a janela de `options.App{Width, Height}` pode estar grande demais para o conteúdo fixo.

### Correção
```css
html, body, #app {
  width: 100%;
  height: 100%;
  margin: 0;
}
body { background: var(--md-sys-color-surface); }

.app-shell {
  display: grid;
  grid-template-rows: auto 1fr;
  height: 100dvh;
}
.app-content {
  overflow-y: auto;
  padding: var(--space-4);
}
.app-content__inner {
  width: 100%;
  max-width: 1120px;          /* limite de leitura, alinhado à esquerda no expanded */
  margin-inline: auto;
}
```
Em Go (`main.go`), definir tamanho mínimo e inicial coerentes:
```go
Width: 960, Height: 640,
MinWidth: 480, MinHeight: 560,
```

### Classes de tamanho de janela (M3)
| Classe | Largura | Layout |
|---|---|---|
| Compact | < 600px | 1 coluna, cards empilhados |
| Medium | 600–839px | 1 coluna larga, margens 24px |
| Expanded | ≥ 840px | 2 colunas: esquerda (Controle + Jogo), direita (Ações + Log/Mapeamento) |

Margens: 16px (compact), 24px (medium), 32px (expanded). Gutter entre cards: 16px.

---

## 3. Cor

Esquema dinâmico M3 gerado a partir da semente **primary seed `#7C9CFF`** (azul-pervinca, já usado no botão "Escolher Executável / Pasta"). Valores abaixo são o tema escuro.

### Tokens de cor (dark)
| Token | Valor | Uso |
|---|---|---|
| `--md-sys-color-primary` | `#A9BFFF` | Ações primárias, ícones de seção |
| `--md-sys-color-on-primary` | `#0B1E4D` | Texto sobre primary |
| `--md-sys-color-primary-container` | `#2B3F7A` | Botão tonal destacado, seleção |
| `--md-sys-color-on-primary-container` | `#DCE4FF` | |
| `--md-sys-color-secondary` | `#BFC6DC` | Ações secundárias |
| `--md-sys-color-secondary-container` | `#3F4759` | Chips, campos |
| `--md-sys-color-tertiary` | `#B8D98B` | Estado "ok/conectado", botão atualizar |
| `--md-sys-color-tertiary-container` | `#2E3F17` | Fundo do botão atualizar (verde escuro atual) |
| `--md-sys-color-on-tertiary-container` | `#D4F5A4` | |
| `--md-sys-color-error` | `#FFB4AB` | Falhas |
| `--md-sys-color-error-container` | `#93000A` | |
| `--md-sys-color-surface` | `#1B1B24` | Fundo da janela |
| `--md-sys-color-surface-container-lowest` | `#16161E` | Fundo atrás do scroll |
| `--md-sys-color-surface-container-low` | `#1F2030` | Cards |
| `--md-sys-color-surface-container` | `#232537` | Cabeçalho do card |
| `--md-sys-color-surface-container-high` | `#2D2F44` | Campos, select |
| `--md-sys-color-on-surface` | `#E3E1EC` | Texto principal |
| `--md-sys-color-on-surface-variant` | `#C5C6D4` | Texto secundário, rótulos |
| `--md-sys-color-outline` | `#8F90A0` | Bordas de foco/campos |
| `--md-sys-color-outline-variant` | `#444656` | Divisores, borda tracejada |

Regras:
- Contraste mínimo 4.5:1 para texto, 3:1 para ícones e bordas de componentes (WCAG AA).
- Cor nunca é o único indicador de estado: acompanhar sempre com ícone ou texto.
- Elevação é expressa por **tom de superfície**, não por sombra. Sombra só em diálogos e menus (nível 2).

---

## 4. Tipografia

Família: **DM Sans** (já em uso) para tudo; **JetBrains Mono** para caminhos, IDs de dispositivo e logs. Fallback: `system-ui, sans-serif`.

| Papel M3 | Tamanho / altura | Peso | Uso |
|---|---|---|---|
| Headline Small | 24 / 32 | 500 | Nome do app "PadBridge" |
| Title Large | 22 / 28 | 500 | Títulos de seção ("Controle Conectado") |
| Title Medium | 16 / 24 | 600 | Título de estado vazio ("Nenhum jogo selecionado") |
| Body Large | 16 / 24 | 400 | Texto corrido |
| Body Medium | 14 / 20 | 400 | Descrições, itens de lista |
| Label Large | 14 / 20 | 600 | Texto de botões |
| Label Medium | 12 / 16 | 500 | Rótulos de campo ("Dispositivo") |
| Label Small | 11 / 16, `letter-spacing: .08em`, caixa alta | 500 | Subtítulo do cabeçalho ("GAMEPAD → XINPUT BRIDGE") |

Expressividade: títulos de seção podem usar peso 600 e tamanho ligeiramente maior que o baseline M3 para criar contraste enfático. Máximo de 2 pesos por tela.

---

## 5. Forma

M3 Expressive usa escala de cantos ampla e mistura de formas.

| Token | Raio | Uso |
|---|---|---|
| `--shape-xs` | 4px | Tooltips, barra de scroll |
| `--shape-sm` | 8px | Chips |
| `--shape-md` | 12px | Campos, select |
| `--shape-lg` | 16px | Estado vazio |
| `--shape-xl` | 28px | **Cards de seção** |
| `--shape-full` | 9999px | Botões, FAB, ícone-botão |

Expressividade: botão primário em pílula; ao pressionar, o raio **morfa** de full para `--shape-lg`. Botões de ícone circulares viram quadrados arredondados (12px) quando ativos/selecionados.

---

## 6. Espaçamento e densidade

Base 4px. Escala: `4, 8, 12, 16, 20, 24, 32, 48`.

- Padding interno do card: 20px (cabeçalho) / 20px (corpo).
- Espaço entre cabeçalho do card e corpo: divisor de 1px `outline-variant` ou, preferencialmente, apenas mudança de tom de superfície.
- Altura mínima de alvo de toque/clique: 40px (desktop), 48px (compact/toque).
- Densidade padrão: confortável. Ofereça "compacto" (-4px de padding vertical) como configuração futura.

---

## 7. Elevação e superfícies

| Nível | Superfície | Sombra |
|---|---|---|
| 0 | `surface` | nenhuma |
| 1 | `surface-container-low` (cards) | nenhuma |
| 2 | `surface-container-high` (campos, menus) | menus: `0 4px 12px rgba(0,0,0,.35)` |
| 3 | Diálogos | `0 8px 24px rgba(0,0,0,.45)` + scrim `rgba(0,0,0,.5)` |

---

## 8. Movimento (motion physics M3 Expressive)

Use animações por **mola**, não por curva fixa.

| Tipo | Rigidez / amortecimento | Uso |
|---|---|---|
| Spatial (posição, tamanho, forma) | stiffness 380, damping 0.8 | Morfar de forma, entrada de card, expandir lista |
| Effects (cor, opacidade) | stiffness 1600, damping 1 | Hover, troca de cor, fade |

Fallback CSS: `cubic-bezier(0.34, 1.56, 0.64, 1)` 350ms (spatial), `cubic-bezier(0.2, 0, 0, 1)` 150ms (effects).

- Entrada dos cards: translateY 12px + fade, escalonado 40ms.
- Botão atualizar: ícone gira 360° enquanto carrega.
- Respeitar `prefers-reduced-motion`: trocar mola por fade de 100ms.

---

## 9. Componentes

### 9.1 App bar (cabeçalho)
- Altura 64px, fundo `surface-container`, ícone de gamepad `primary` 24px.
- Título "PadBridge" Headline Small à esquerda; subtítulo Label Small `on-surface-variant` alinhado à direita (esconder em compact).
- Sticky, sem sombra; ao rolar, tom sobe para `surface-container-high`.

### 9.2 Card de seção
- Fundo `surface-container-low`, raio `--shape-xl` (28px), sem borda.
- Cabeçalho: ícone `primary` 24px + Title Large; fundo `surface-container`.
- Corpo com padding 20px. Gap vertical entre cards: 16px.
- Seções: **Controle Conectado**, **Jogo Alvo**, **Ações**.

### 9.3 Campo de seleção de dispositivo
- Rótulo "Dispositivo" Label Medium à esquerda (ou acima em compact).
- Select: fundo `surface-container-high`, raio 12px, altura 48px, padding 16px; placeholder "Selecione um controle…" `on-surface-variant`; chevron à direita.
- Foco: borda 2px `primary`. Aberto: menu nível 2 com itens de 48px, item selecionado em `secondary-container`.
- Estados: sem controle (placeholder), conectado (chip verde "Conectado" com ícone de check), erro (texto `error` + ícone).

### 9.4 Botão atualizar (icon button tonal)
- 40×40, círculo, fundo `tertiary-container`, ícone `on-tertiary-container`.
- Tooltip "Atualizar dispositivos". Ícone gira durante o carregamento. Vira quadrado arredondado ao pressionar.

### 9.5 Botão primário (filled)
- Pílula, altura 56 (expressivo, "large"), padding 24px, fundo `primary`, texto `on-primary` Label Large, ícone 20px à esquerda ("Escolher Executável / Pasta").
- Hover: camada de estado 8% `on-primary`. Pressed: 12% + morfar para raio 16px.
- Desabilitado: fundo `on-surface` 12%, texto `on-surface` 38%.

### 9.6 Botões secundários
- **Tonal:** fundo `secondary-container`, para ações comuns.
- **Outlined:** borda 1px `outline`, para ações destrutivas leves ou cancelar.
- **Text:** só para ações terciárias dentro de diálogos.
- Grupo de botões conectado (M3 Expressive) para ações relacionadas: cantos internos 4px, externos full; item selecionado morfa para pílula completa.

### 9.7 Estado vazio
- Caixa com borda tracejada 1px `outline-variant`, raio 16px, padding 32px, centralizado.
- Ícone 32px `on-surface-variant`, título Title Medium, descrição Body Medium `on-surface-variant`.
- Após selecionar jogo: substituir por **cartão do jogo** (ícone do exe, nome em Title Medium, caminho em JetBrains Mono truncado no meio, botão "Trocar" tonal).

### 9.8 Ações
- Lista de ações em grupo conectado ou grade de botões tonais: **Aplicar bridge**, **Reverter**, **Testar controle**, **Abrir pasta**.
- A ação primária (Aplicar) é filled; as demais tonais.
- Desabilitar com tooltip explicando o pré-requisito ("Selecione um jogo primeiro").

### 9.9 Feedback
- **Snackbar** inferior, fundo `inverse-surface`, 4s, com ação "Desfazer" quando aplicável.
- **Progresso:** indicador linear (ou "wavy" expressivo) abaixo do cabeçalho do card em operação longa.
- **Diálogo** para confirmações destrutivas (reverter arquivos do jogo): raio 28px, scrim 50%.

### 9.10 Scrollbar
- 8px, trilha transparente, polegar `outline-variant`, hover `outline`, raio full. Ocultar a barra fora do hover em desktop.

---

## 10. Ícones

- Conjunto: **Material Symbols Rounded**, peso 400, grade 0, tamanho óptico 24.
- Ícones de seção preenchidos (`FILL 1`) em `primary`; ícones de ação em contorno.
- Tamanhos: 20 (dentro de botão), 24 (padrão), 32 (estado vazio).

---

## 11. Acessibilidade

- Foco visível sempre: anel 2px `primary` com offset 2px.
- Navegação completa por teclado (Tab, setas no select, Enter/Espaço).
- Rótulos ARIA em botões só de ícone; `aria-live="polite"` no snackbar e na área de status do controle.
- Suporte a gamepad na própria UI é bônus: setas D-pad movem foco, A confirma, B volta.
- Texto mínimo 12px; zoom até 200% sem perda de função.

---

## 12. Tokens CSS (ponto de partida)

```css
:root {
  --md-sys-color-primary: #A9BFFF;
  --md-sys-color-on-primary: #0B1E4D;
  --md-sys-color-primary-container: #2B3F7A;
  --md-sys-color-on-primary-container: #DCE4FF;
  --md-sys-color-secondary-container: #3F4759;
  --md-sys-color-tertiary-container: #2E3F17;
  --md-sys-color-on-tertiary-container: #D4F5A4;
  --md-sys-color-error: #FFB4AB;
  --md-sys-color-surface: #1B1B24;
  --md-sys-color-surface-container-low: #1F2030;
  --md-sys-color-surface-container: #232537;
  --md-sys-color-surface-container-high: #2D2F44;
  --md-sys-color-on-surface: #E3E1EC;
  --md-sys-color-on-surface-variant: #C5C6D4;
  --md-sys-color-outline: #8F90A0;
  --md-sys-color-outline-variant: #444656;

  --shape-sm: 8px; --shape-md: 12px; --shape-lg: 16px; --shape-xl: 28px; --shape-full: 9999px;
  --space-1: 4px; --space-2: 8px; --space-3: 12px; --space-4: 16px; --space-5: 20px; --space-6: 24px; --space-8: 32px;

  --motion-spatial: 350ms cubic-bezier(0.34, 1.56, 0.64, 1);
  --motion-effects: 150ms cubic-bezier(0.2, 0, 0, 1);

  font-family: "DM Sans", system-ui, sans-serif;
}
@media (prefers-reduced-motion: reduce) {
  :root { --motion-spatial: 100ms linear; --motion-effects: 100ms linear; }
}
```

---

## 13. Checklist de implementação

- [ ] Remover largura/altura fixas e `margin: auto` do container raiz (seção 2).
- [ ] Definir `MinWidth/MinHeight` e tamanho inicial no `options.App` do Wails.
- [ ] Centralizar tokens em um único `tokens.css` importado no `main`.
- [ ] Trocar bordas de card por superfícies tonais e raio 28px.
- [ ] Botão primário em pílula 56px com morfar ao pressionar.
- [ ] Layout 2 colunas a partir de 840px.
- [ ] Estados: sem controle, conectado, erro, carregando, jogo selecionado.
- [ ] Snackbar e diálogo de confirmação para ações destrutivas.
- [ ] Verificar contraste e `prefers-reduced-motion`.
