(() => {
  'use strict';

  const api = window.go?.main?.App || null;
  const rt = window.runtime || null;

  const state = {
    gamepads: [],
    selectedPadPath: '',
    monitoringPath: '',
    axes: { 0: 0, 1: 0, 2: 0, 3: 0 },
    pressedButtons: new Set(),
    game: null,
    profiles: [],
    selectedProfile: '',
    lastSdlConfig: '',
    snackbarTimer: null,
  };

  const els = {
    appBar: document.getElementById('appBar'),
    appContent: document.getElementById('appContent'),
    headerPadStatus: document.getElementById('headerPadStatus'),
    headerPadStatusText: document.getElementById('headerPadStatusText'),

    btnRefreshPads: document.getElementById('btnRefreshPads'),
    gamepadProgress: document.getElementById('gamepadProgress'),
    gamepadSelectBtn: document.getElementById('gamepadSelectBtn'),
    gamepadSelectValue: document.getElementById('gamepadSelectValue'),
    gamepadListbox: document.getElementById('gamepadListbox'),
    gamepadErrorBox: document.getElementById('gamepadErrorBox'),
    gamepadErrorText: document.getElementById('gamepadErrorText'),
    gamepadDetails: document.getElementById('gamepadDetails'),
    gamepadProtocolChip: document.getElementById('gamepadProtocolChip'),
    gamepadCountsChip: document.getElementById('gamepadCountsChip'),
    gamepadVidPid: document.getElementById('gamepadVidPid'),
    gamepadDevPath: document.getElementById('gamepadDevPath'),
    gamepadGuid: document.getElementById('gamepadGuid'),
    btnCopyGuid: document.getElementById('btnCopyGuid'),

    btnToggleMonitor: document.getElementById('btnToggleMonitor'),
    btnToggleMonitorText: document.getElementById('btnToggleMonitorText'),
    testerLiveArea: document.getElementById('testerLiveArea'),
    stickLeftDot: document.getElementById('stickLeftDot'),
    stickRightDot: document.getElementById('stickRightDot'),
    stickLeftCoords: document.getElementById('stickLeftCoords'),
    stickRightCoords: document.getElementById('stickRightCoords'),
    testerButtonsGrid: document.getElementById('testerButtonsGrid'),

    gameProgress: document.getElementById('gameProgress'),
    gameEmptyState: document.getElementById('gameEmptyState'),
    btnSelectGameEmpty: document.getElementById('btnSelectGameEmpty'),
    gameSelectedState: document.getElementById('gameSelectedState'),
    gameFileName: document.getElementById('gameFileName'),
    gameManifestChip: document.getElementById('gameManifestChip'),
    gameDirPath: document.getElementById('gameDirPath'),
    btnChangeGame: document.getElementById('btnChangeGame'),
    gameArchChip: document.getElementById('gameArchChip'),
    gameDllsChip: document.getElementById('gameDllsChip'),
    antiCheatBanner: document.getElementById('antiCheatBanner'),
    antiCheatText: document.getElementById('antiCheatText'),

    profileSelectBtn: document.getElementById('profileSelectBtn'),
    profileSelectValue: document.getElementById('profileSelectValue'),
    profileListbox: document.getElementById('profileListbox'),

    actionProgress: document.getElementById('actionProgress'),
    actionsHint: document.getElementById('actionsHint'),
    actionsHintText: document.getElementById('actionsHintText'),
    btnInject: document.getElementById('btnInject'),
    btnCopySDL: document.getElementById('btnCopySDL'),
    btnRevert: document.getElementById('btnRevert'),

    outputPanel: document.getElementById('outputPanel'),
    outputMessage: document.getElementById('outputMessage'),
    outputFilesWrap: document.getElementById('outputFilesWrap'),
    outputFilesList: document.getElementById('outputFilesList'),
    outputSdlWrap: document.getElementById('outputSdlWrap'),
    outputSdlCode: document.getElementById('outputSdlCode'),
    btnCopyOutputSdl: document.getElementById('btnCopyOutputSdl'),

    activityLog: document.getElementById('activityLog'),
    btnClearLog: document.getElementById('btnClearLog'),

    revertDialog: document.getElementById('revertDialog'),
    btnCancelRevert: document.getElementById('btnCancelRevert'),
    btnConfirmRevert: document.getElementById('btnConfirmRevert'),

    snackbar: document.getElementById('snackbar'),
    snackbarText: document.getElementById('snackbarText'),
    snackbarAction: document.getElementById('snackbarAction'),
  };

  function formatHex16(num) {
    return Number(num || 0).toString(16).padStart(4, '0').toLowerCase();
  }

  function nowTime() {
    const d = new Date();
    return d.toTimeString().slice(0, 5);
  }

  function addLog(message, tone = 'default') {
    const li = document.createElement('li');
    li.className = 'activity-log__item';
    if (tone === 'error') li.classList.add('activity-log__item--error');
    if (tone === 'success') li.classList.add('activity-log__item--success');
    if (tone === 'muted') li.classList.add('activity-log__item--muted');

    const time = document.createElement('span');
    time.className = 'activity-log__time mono-nums';
    time.textContent = nowTime();

    const text = document.createElement('span');
    text.textContent = message;

    li.append(time, text);
    els.activityLog.prepend(li);
  }

  function showSnackbar(message, actionLabel = '', onAction = null) {
    if (state.snackbarTimer) {
      clearTimeout(state.snackbarTimer);
      state.snackbarTimer = null;
    }
    els.snackbarText.textContent = message;
    if (actionLabel && typeof onAction === 'function') {
      els.snackbarAction.textContent = actionLabel;
      els.snackbarAction.hidden = false;
      els.snackbarAction.onclick = () => {
        els.snackbar.hidden = true;
        onAction();
      };
    } else {
      els.snackbarAction.hidden = true;
      els.snackbarAction.onclick = null;
    }
    els.snackbar.hidden = false;
    state.snackbarTimer = setTimeout(() => {
      els.snackbar.hidden = true;
    }, 4000);
  }

  async function copyToClipboard(text, successMsg) {
    if (!text) return;
    try {
      await navigator.clipboard.writeText(text);
      showSnackbar(successMsg);
    } catch {
      showSnackbar('Não foi possível copiar para a área de transferência.');
    }
  }

  // Accessible M3 Select Menu Controller
  function setupDropdown(btnEl, listEl, onSelect) {
    let focusedIndex = -1;

    function close() {
      btnEl.setAttribute('aria-expanded', 'false');
      listEl.hidden = true;
      focusedIndex = -1;
    }

    function open() {
      // Close any other open dropdowns
      document.querySelectorAll('.m3-menu:not([hidden])').forEach((menu) => {
        if (menu !== listEl) {
          menu.hidden = true;
          const owner = menu.previousElementSibling;
          if (owner) owner.setAttribute('aria-expanded', 'false');
        }
      });
      btnEl.setAttribute('aria-expanded', 'true');
      listEl.hidden = false;
      const options = Array.from(listEl.querySelectorAll('[role="option"]'));
      const selectedIdx = options.findIndex((opt) => opt.getAttribute('aria-selected') === 'true');
      focusedIndex = selectedIdx >= 0 ? selectedIdx : 0;
      updateFocus(options);
      listEl.focus();
    }

    function updateFocus(options) {
      options.forEach((opt, idx) => {
        opt.classList.toggle('is-focused', idx === focusedIndex);
        if (idx === focusedIndex) opt.scrollIntoView({ block: 'nearest' });
      });
    }

    btnEl.addEventListener('click', (e) => {
      e.stopPropagation();
      const expanded = btnEl.getAttribute('aria-expanded') === 'true';
      if (expanded) close();
      else open();
    });

    btnEl.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowDown' || e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        open();
      }
    });

    listEl.addEventListener('keydown', (e) => {
      const options = Array.from(listEl.querySelectorAll('[role="option"]'));
      if (!options.length) {
        if (e.key === 'Escape') {
          close();
          btnEl.focus();
        }
        return;
      }

      if (e.key === 'ArrowDown') {
        e.preventDefault();
        focusedIndex = (focusedIndex + 1) % options.length;
        updateFocus(options);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        focusedIndex = (focusedIndex - 1 + options.length) % options.length;
        updateFocus(options);
      } else if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        const opt = options[focusedIndex];
        if (opt) {
          onSelect(opt.dataset.value);
          close();
          btnEl.focus();
        }
      } else if (e.key === 'Escape' || e.key === 'Tab') {
        close();
        btnEl.focus();
      }
    });

    listEl.addEventListener('click', (e) => {
      const opt = e.target.closest('[role="option"]');
      if (!opt) return;
      onSelect(opt.dataset.value);
      close();
      btnEl.focus();
    });

    document.addEventListener('click', (e) => {
      if (!btnEl.contains(e.target) && !listEl.contains(e.target)) {
        close();
      }
    });
  }

  function getSelectedPad() {
    return state.gamepads.find((p) => p.path === state.selectedPadPath) || null;
  }

  function renderGamepadList() {
    els.gamepadListbox.innerHTML = '';
    if (!state.gamepads.length) {
      const empty = document.createElement('li');
      empty.className = 'm3-menu__empty';
      empty.textContent = 'Nenhum controle detectado em /dev/input/js*';
      els.gamepadListbox.appendChild(empty);
      return;
    }

    state.gamepads.forEach((pad) => {
      const li = document.createElement('li');
      li.className = 'm3-menu__option';
      li.setAttribute('role', 'option');
      li.dataset.value = pad.path;
      li.setAttribute('aria-selected', pad.path === state.selectedPadPath ? 'true' : 'false');

      const main = document.createElement('div');
      main.className = 'm3-menu__option-main';

      const title = document.createElement('span');
      title.className = 'm3-menu__option-title';
      title.textContent = pad.name || 'Controle sem nome';

      const sub = document.createElement('span');
      sub.className = 'm3-menu__option-sub';
      sub.textContent = `${pad.path} · ${formatHex16(pad.vendorId)}:${formatHex16(pad.productId)}`;

      main.append(title, sub);
      li.appendChild(main);
      els.gamepadListbox.appendChild(li);
    });
  }

  function renderSelectedGamepad() {
    const pad = getSelectedPad();
    if (!pad) {
      els.gamepadSelectValue.textContent = state.gamepads.length
        ? 'Selecione um controle…'
        : 'Nenhum controle encontrado';
      els.gamepadSelectValue.classList.add('m3-select__placeholder');
      els.gamepadDetails.hidden = true;
      return;
    }

    els.gamepadSelectValue.textContent = pad.name || pad.path;
    els.gamepadSelectValue.classList.remove('m3-select__placeholder');
    els.gamepadDetails.hidden = false;

    els.gamepadProtocolChip.textContent = pad.isXInput ? 'XInput nativo' : 'DirectInput / HID';
    els.gamepadCountsChip.textContent = `${pad.axes} eixos · ${pad.buttons} botões`;
    els.gamepadVidPid.textContent = `${formatHex16(pad.vendorId)}:${formatHex16(pad.productId)}`;
    els.gamepadDevPath.textContent = pad.path;
    els.gamepadGuid.textContent = pad.sdlGuid || '—';

    renderTesterButtonPills(pad.buttons);
  }

  function renderTesterButtonPills(count) {
    els.testerButtonsGrid.innerHTML = '';
    const total = Math.max(0, Math.min(count || 16, 32));
    for (let i = 0; i < total; i++) {
      const pill = document.createElement('span');
      pill.className = 'tester-btn-pill';
      pill.dataset.btn = String(i);
      pill.textContent = `B${i}`;
      if (state.pressedButtons.has(i)) pill.classList.add('is-pressed');
      els.testerButtonsGrid.appendChild(pill);
    }
  }

  function updateHeaderStatus() {
    const count = state.gamepads.length;
    els.headerPadStatus.classList.remove('status-pill--connected', 'status-pill--error');
    if (!api) {
      els.headerPadStatus.classList.add('status-pill--error');
      els.headerPadStatusText.textContent = 'Backend Wails offline';
      return;
    }
    if (count > 0) {
      els.headerPadStatus.classList.add('status-pill--connected');
      els.headerPadStatusText.textContent = count === 1 ? '1 controle ativo' : `${count} controles ativos`;
    } else {
      els.headerPadStatusText.textContent = 'Nenhum controle';
    }
  }

  function updateActionState() {
    const pad = getSelectedPad();
    const game = state.game;
    const ready = Boolean(pad && game && api);

    els.btnInject.disabled = !ready;
    els.btnCopySDL.disabled = !ready;
    els.btnRevert.disabled = !(game && api);

    if (!api) {
      els.actionsHint.hidden = false;
      els.actionsHintText.textContent = 'Execute dentro do aplicativo PadBridge para interagir com o sistema.';
    } else if (!pad && !game) {
      els.actionsHint.hidden = false;
      els.actionsHintText.textContent = 'Selecione um controle e um jogo para aplicar o bridge.';
    } else if (!pad) {
      els.actionsHint.hidden = false;
      els.actionsHintText.textContent = 'Conecte e selecione um controle para continuar.';
    } else if (!game) {
      els.actionsHint.hidden = false;
      els.actionsHintText.textContent = 'Selecione o executável ou a pasta do jogo alvo.';
    } else {
      els.actionsHint.hidden = true;
    }
  }

  async function refreshGamepads() {
    if (!api) {
      updateHeaderStatus();
      updateActionState();
      return;
    }

    els.btnRefreshPads.classList.add('is-spinning');
    els.gamepadProgress.hidden = false;
    els.gamepadErrorBox.hidden = true;

    try {
      const pads = (await api.GetGamepads()) || [];
      state.gamepads = pads;

      if (!pads.some((p) => p.path === state.selectedPadPath)) {
        if (state.monitoringPath) await stopMonitor();
        state.selectedPadPath = pads.length ? pads[0].path : '';
      }

      renderGamepadList();
      renderSelectedGamepad();
      updateHeaderStatus();
      updateActionState();
      addLog(pads.length ? `${pads.length} controle(s) encontrado(s).` : 'Nenhum controle detectado.');
    } catch (err) {
      els.gamepadErrorBox.hidden = false;
      els.gamepadErrorText.textContent = String(err);
      addLog(`Erro ao listar controles: ${err}`, 'error');
    } finally {
      els.btnRefreshPads.classList.remove('is-spinning');
      els.gamepadProgress.hidden = true;
    }
  }

  async function stopMonitor() {
    if (!api || !state.monitoringPath) return;
    try {
      await api.StopGamepadMonitor(state.monitoringPath);
    } catch {
      // ignore stop errors on device removal
    }
    state.monitoringPath = '';
    state.pressedButtons.clear();
    state.axes = { 0: 0, 1: 0, 2: 0, 3: 0 };
    els.testerLiveArea.hidden = true;
    els.btnToggleMonitor.setAttribute('aria-pressed', 'false');
    els.btnToggleMonitorText.textContent = 'Testar controle';
  }

  async function toggleMonitor() {
    const pad = getSelectedPad();
    if (!pad || !api) return;

    if (state.monitoringPath === pad.path) {
      await stopMonitor();
      addLog('Monitoramento de controle parado.');
      return;
    }

    if (state.monitoringPath) await stopMonitor();

    try {
      await api.StartGamepadMonitor(pad.path);
      state.monitoringPath = pad.path;
      state.pressedButtons.clear();
      els.testerLiveArea.hidden = false;
      els.btnToggleMonitor.setAttribute('aria-pressed', 'true');
      els.btnToggleMonitorText.textContent = 'Parar teste';
      addLog(`Monitorando ${pad.name || pad.path}…`);
    } catch (err) {
      showSnackbar(`Erro ao iniciar monitor: ${err}`);
      addLog(`Erro ao iniciar monitor: ${err}`, 'error');
    }
  }

  function handleGamepadEvent(ev) {
    if (!ev || ev.path !== state.monitoringPath) return;
    // Type 1 = button, Type 2 = axis
    if (ev.type === 1) {
      if (ev.value) state.pressedButtons.add(ev.number);
      else state.pressedButtons.delete(ev.number);
      const pill = els.testerButtonsGrid.querySelector(`[data-btn="${ev.number}"]`);
      if (pill) pill.classList.toggle('is-pressed', Boolean(ev.value));
    } else if (ev.type === 2) {
      state.axes[ev.number] = ev.value;
      updateStickVisuals();
    }
  }

  function updateStickVisuals() {
    const maxOffset = 28;
    const lx = ((state.axes[0] || 0) / 32767) * maxOffset;
    const ly = ((state.axes[1] || 0) / 32767) * maxOffset;
    const rx = ((state.axes[2] || 0) / 32767) * maxOffset;
    const ry = ((state.axes[3] || 0) / 32767) * maxOffset;

    els.stickLeftDot.style.transform = `translate(${lx.toFixed(1)}px, ${ly.toFixed(1)}px)`;
    els.stickRightDot.style.transform = `translate(${rx.toFixed(1)}px, ${ry.toFixed(1)}px)`;
    els.stickLeftCoords.textContent = `${state.axes[0] || 0}, ${state.axes[1] || 0}`;
    els.stickRightCoords.textContent = `${state.axes[2] || 0}, ${state.axes[3] || 0}`;
  }

  async function loadProfiles() {
    if (!api) return;
    try {
      const profiles = (await api.GetProfiles()) || [];
      state.profiles = profiles;
      renderProfileList();
    } catch (err) {
      addLog(`Erro ao carregar perfis: ${err}`, 'error');
    }
  }

  function renderProfileList() {
    els.profileListbox.innerHTML = '';

    const autoOpt = document.createElement('li');
    autoOpt.className = 'm3-menu__option';
    autoOpt.setAttribute('role', 'option');
    autoOpt.dataset.value = '';
    autoOpt.setAttribute('aria-selected', state.selectedProfile === '' ? 'true' : 'false');
    autoOpt.innerHTML = '<div class="m3-menu__option-main"><span class="m3-menu__option-title">Automático (padrão)</span></div>';
    els.profileListbox.appendChild(autoOpt);

    state.profiles.forEach((prof) => {
      const li = document.createElement('li');
      li.className = 'm3-menu__option';
      li.setAttribute('role', 'option');
      li.dataset.value = prof.name;
      li.setAttribute('aria-selected', state.selectedProfile === prof.name ? 'true' : 'false');

      const main = document.createElement('div');
      main.className = 'm3-menu__option-main';
      const title = document.createElement('span');
      title.className = 'm3-menu__option-title';
      title.textContent = prof.name;
      main.appendChild(title);

      li.appendChild(main);
      els.profileListbox.appendChild(li);
    });
  }

  async function selectGame() {
    if (!api) return;
    els.gameProgress.hidden = false;
    try {
      const filePath = await api.SelectGameFile();
      if (!filePath) return;

      const insp = await api.InspectGame(filePath);
      state.game = insp;
      renderSelectedGame();
      updateActionState();
      addLog(`Jogo inspecionado: ${insp.path} (${insp.arch})`);
    } catch (err) {
      showSnackbar(`Erro ao inspecionar jogo: ${err}`);
      addLog(`Erro ao inspecionar jogo: ${err}`, 'error');
    } finally {
      els.gameProgress.hidden = true;
    }
  }

  function renderSelectedGame() {
    const game = state.game;
    if (!game) {
      els.gameEmptyState.hidden = false;
      els.gameSelectedState.hidden = true;
      return;
    }

    els.gameEmptyState.hidden = true;
    els.gameSelectedState.hidden = false;

    const parts = game.path.split(/[\\/]/);
    els.gameFileName.textContent = parts[parts.length - 1] || game.path;
    els.gameDirPath.textContent = game.gameDir || game.path;
    els.gameDirPath.title = game.gameDir || game.path;
    els.gameManifestChip.hidden = !game.hasManifest;

    const archLabel = game.isWindowsPE ? `Windows PE (${game.arch})` : 'Linux nativo';
    els.gameArchChip.textContent = `Arquitetura: ${archLabel}`;

    const dlls = game.targetDlls?.length ? game.targetDlls.join(', ') : 'Nenhuma DLL XInput';
    els.gameDllsChip.textContent = `DLLs: ${dlls}`;

    if (game.antiCheatAlert) {
      els.antiCheatBanner.hidden = false;
      els.antiCheatText.textContent = game.antiCheatAlert;
    } else {
      els.antiCheatBanner.hidden = true;
    }
  }

  async function injectBridge() {
    const pad = getSelectedPad();
    if (!api || !pad || !state.game) return;

    els.actionProgress.hidden = false;
    els.btnInject.disabled = true;

    try {
      const res = await api.InjectConfig(state.game.path, pad.path, state.selectedProfile);
      state.game.hasManifest = true;
      state.lastSdlConfig = res.sdlConfig || '';
      renderSelectedGame();

      els.outputPanel.hidden = false;
      els.outputMessage.textContent = res.message || 'Bridge aplicado com sucesso.';

      if (res.filesCreated?.length) {
        els.outputFilesWrap.hidden = false;
        els.outputFilesList.innerHTML = '';
        res.filesCreated.forEach((f) => {
          const li = document.createElement('li');
          li.className = 'file-list__item';
          li.textContent = f;
          els.outputFilesList.appendChild(li);
        });
      } else {
        els.outputFilesWrap.hidden = true;
      }

      if (res.sdlConfig) {
        els.outputSdlWrap.hidden = false;
        els.outputSdlCode.textContent = res.sdlConfig;
      } else {
        els.outputSdlWrap.hidden = true;
      }

      addLog(res.message || 'Bridge aplicado.', 'success');
      showSnackbar('Bridge aplicado com sucesso!', 'Copiar SDL', () => {
        copyToClipboard(state.lastSdlConfig, 'SDL_GAMECONTROLLERCONFIG copiado!');
      });
    } catch (err) {
      showSnackbar(`Falha ao aplicar bridge: ${err}`);
      addLog(`Falha ao aplicar bridge: ${err}`, 'error');
    } finally {
      els.actionProgress.hidden = true;
      updateActionState();
    }
  }

  async function copySdlConfig() {
    const pad = getSelectedPad();
    if (!api || !pad || !state.game) return;
    try {
      const sdl = await api.GetSDLConfigString(state.game.path, pad.path);
      state.lastSdlConfig = sdl;
      await copyToClipboard(sdl, 'SDL_GAMECONTROLLERCONFIG copiado!');
    } catch (err) {
      showSnackbar(`Erro ao gerar SDL Config: ${err}`);
    }
  }

  async function confirmRevert() {
    if (!api || !state.game) return;
    els.revertDialog.close();
    els.actionProgress.hidden = false;

    try {
      await api.RevertConfig(state.game.gameDir || state.game.path);
      state.game.hasManifest = false;
      els.outputPanel.hidden = true;
      renderSelectedGame();
      addLog('Arquivos do PadBridge removidos com segurança.', 'success');
      showSnackbar('Arquivos revertidos com sucesso.');
    } catch (err) {
      showSnackbar(`Erro ao reverter arquivos: ${err}`);
      addLog(`Erro ao reverter: ${err}`, 'error');
    } finally {
      els.actionProgress.hidden = true;
      updateActionState();
    }
  }

  // Event Listeners
  els.appContent.addEventListener('scroll', () => {
    els.appBar.classList.toggle('is-scrolled', els.appContent.scrollTop > 4);
  });

  els.btnRefreshPads.addEventListener('click', refreshGamepads);
  els.btnCopyGuid.addEventListener('click', () => {
    const pad = getSelectedPad();
    if (pad?.sdlGuid) copyToClipboard(pad.sdlGuid, 'SDL2 GUID copiado!');
  });
  els.btnToggleMonitor.addEventListener('click', toggleMonitor);

  els.btnSelectGameEmpty.addEventListener('click', selectGame);
  els.btnChangeGame.addEventListener('click', selectGame);

  els.btnInject.addEventListener('click', injectBridge);
  els.btnCopySDL.addEventListener('click', copySdlConfig);
  els.btnCopyOutputSdl.addEventListener('click', () => {
    copyToClipboard(state.lastSdlConfig, 'SDL_GAMECONTROLLERCONFIG copiado!');
  });

  els.btnRevert.addEventListener('click', () => {
    if (state.game) els.revertDialog.showModal();
  });
  els.btnCancelRevert.addEventListener('click', () => els.revertDialog.close());
  els.btnConfirmRevert.addEventListener('click', confirmRevert);

  els.btnClearLog.addEventListener('click', () => {
    els.activityLog.innerHTML = '';
    addLog('Registro limpo.', 'muted');
  });

  setupDropdown(els.gamepadSelectBtn, els.gamepadListbox, async (value) => {
    if (state.monitoringPath && state.monitoringPath !== value) {
      await stopMonitor();
    }
    state.selectedPadPath = value;
    renderGamepadList();
    renderSelectedGamepad();
    updateActionState();
  });

  setupDropdown(els.profileSelectBtn, els.profileListbox, (value) => {
    state.selectedProfile = value;
    els.profileSelectValue.textContent = value || 'Automático (padrão)';
    renderProfileList();
  });

  if (rt && typeof rt.EventsOn === 'function') {
    rt.EventsOn('gamepad-event', handleGamepadEvent);
  }

  // Initialize
  updateHeaderStatus();
  updateActionState();
  refreshGamepads();
  loadProfiles();
})();
