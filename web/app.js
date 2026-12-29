(() => {
  const AVATARS = [
    "😀", "😎", "🦊", "🐺",
    "🐱", "🐶", "🐼", "🐯",
    "🐸", "🦉", "🧙", "🕵️",
    "👻", "🧛", "🤠", "🎭",
  ];

  const STORAGE = {
    name: "werewolf_lan_name",
    avatar: "werewolf_lan_avatar",
    playerId: "werewolf_lan_player_id",
    token: "werewolf_lan_session_token",
  };

  let ws = null;
  let reconnectTimer = null;
  let currentState = null;
  let serverInfo = null;
  let selectedAvatar = localStorage.getItem(STORAGE.avatar) || "🐺";
  let editAvatar = selectedAvatar;
  let activeLANURL = "";
  let toastTimer = null;
  let localTimeLeft = 0;
  let localTimerHandle = null;
  let lastVibeKey = "";
  let peekingRole = false;

  const $ = (id) => document.getElementById(id);

  const el = {
    toast: $("toast"),
    joinScreen: $("join-screen"),
    lobbyScreen: $("lobby-screen"),
    gameScreen: $("game-screen"),

    joinRoomCode: $("join-room-code"),
    joinConnBadge: $("join-conn-badge"),
    joinForm: $("join-form"),
    playerName: $("player-name"),
    avatarPicker: $("avatar-picker"),
    reconnectNote: $("reconnect-note"),

    lobbyRoomCode: $("lobby-room-code"),
    connStatus: $("conn-status"),
    btnShowQR: $("btn-show-qr"),
    btnEditProfile: $("btn-edit-profile"),

    playerCount: $("player-count"),
    playingCountBadge: $("playing-count-badge"),
    playerList: $("player-list"),
    btnToggleReady: $("btn-toggle-ready"),
    playerReadyBar: $("player-ready-bar"),

    qrInlineImg: $("qr-inline-img"),
    qrModalImg: $("qr-modal-img"),
    lanURLSelect: $("lan-url-select"),
    lanURLText: $("lan-url-text"),
    lanURLModalText: $("lan-url-modal-text"),
    btnCopyURL: $("btn-copy-url"),
    btnCopyURLModal: $("btn-copy-url-modal"),

    hostOnlyTagGM: $("host-only-tag-gm"),
    gmModeGrid: $("gm-mode-grid"),
    gameModeGrid: $("game-mode-grid"),
    ruleWitchProtected: $("rule-witch-protected"),
    ruleWitchTwo: $("rule-witch-two"),
    ruleRevealDeath: $("rule-reveal-death"),

    roleTotal: $("role-total"),
    roleNeeded: $("role-needed"),
    roleList: $("role-list"),
    roleWarning: $("role-warning"),
    btnAutoBalance: $("btn-auto-balance"),
    btnStartGame: $("btn-start-game"),

    gamePhaseIcon: $("game-phase-icon"),
    gamePhaseTitle: $("game-phase-title"),
    gameRoomCode: $("game-room-code"),
    gameAliveMeta: $("game-alive-meta"),
    gameTimer: $("game-timer"),
    hostCtrlBar: $("host-ctrl-bar"),
    hostCtrlLabel: $("host-ctrl-label"),
    btnAddTime: $("btn-add-time"),
    btnTogglePause: $("btn-toggle-pause"),
    btnAdvancePhase: $("btn-advance-phase"),
    myRoleStrip: $("my-role-strip"),
    myRoleStripValue: $("my-role-strip-value"),
    btnPeekRole: $("btn-peek-role"),
    gameContent: $("game-content"),
    gmPanel: $("gm-panel"),
    gmNightStatus: $("gm-night-status"),
    gmPlayerList: $("gm-player-list"),
    gmLogList: $("gm-log-list"),

    qrModal: $("qr-modal"),
    profileModal: $("profile-modal"),
    profileForm: $("profile-form"),
    editNameInput: $("edit-name-input"),
    editAvatarPicker: $("edit-avatar-picker"),
  };

  function showToast(message, kind = "") {
    el.toast.textContent = message;
    el.toast.className = "toast" + (kind ? " " + kind : "");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.toast.classList.add("hidden"), 3000);
  }

  function renderAvatarPicker(container, selected, onPick) {
    container.innerHTML = "";
    AVATARS.forEach((emoji) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "avatar-btn" + (emoji === selected ? " selected" : "");
      btn.textContent = emoji;
      btn.addEventListener("click", () => {
        onPick(emoji);
        renderAvatarPicker(container, emoji, onPick);
      });
      container.appendChild(btn);
    });
  }

  function wsURL() {
    const proto = location.protocol === "https:" ? "wss:" : "ws:";
    return `${proto}//${location.host}/ws`;
  }

  function send(type, payload = {}) {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      showToast("Chưa kết nối được tới máy Host.", "error");
      return;
    }
    ws.send(JSON.stringify({ type, payload }));
  }

  function updateQR(url) {
    if (!url) return;
    activeLANURL = url;
    const qrSrc = `/api/qr?url=${encodeURIComponent(url)}`;
    el.qrInlineImg.src = qrSrc;
    el.qrModalImg.src = qrSrc;
    el.lanURLText.textContent = url;
    el.lanURLModalText.textContent = url;
  }

  async function fetchServerInfo() {
    try {
      const res = await fetch("/api/info", { cache: "no-store" });
      if (!res.ok) return;
      serverInfo = await res.json();
      el.joinRoomCode.textContent = serverInfo.roomCode || "----";
      el.lobbyRoomCode.textContent = serverInfo.roomCode || "----";

      const urls = serverInfo.allUrls || [serverInfo.lanUrl];
      if (urls.length > 1) {
        el.lanURLSelect.innerHTML = "";
        urls.forEach((u) => {
          const opt = document.createElement("option");
          opt.value = u;
          opt.textContent = u;
          el.lanURLSelect.appendChild(opt);
        });
        el.lanURLSelect.classList.remove("hidden");
        el.lanURLText.classList.add("hidden");
      } else {
        el.lanURLSelect.classList.add("hidden");
        el.lanURLText.classList.remove("hidden");
      }
      updateQR(serverInfo.lanUrl);
    } catch (_) {}
  }

  function setConnUI(connected) {
    if (connected) {
      el.joinConnBadge.textContent = "● Đã kết nối LAN";
      el.joinConnBadge.className = "pill pill-ok";
      el.connStatus.textContent = "● Trực tuyến";
      el.connStatus.className = "conn-ok";
    } else {
      el.joinConnBadge.textContent = "Mất kết nối...";
      el.joinConnBadge.className = "pill pill-muted";
      el.connStatus.textContent = "● Mất kết nối";
      el.connStatus.className = "conn-bad";
    }
  }

  function connectWS() {
    clearTimeout(reconnectTimer);
    try {
      ws = new WebSocket(wsURL());
    } catch (_) {
      scheduleReconnect();
      return;
    }

    ws.onopen = () => {
      setConnUI(true);
      const savedId = localStorage.getItem(STORAGE.playerId);
      const savedToken = localStorage.getItem(STORAGE.token);
      if (savedId && savedToken) {
        el.reconnectNote.classList.remove("hidden");
        send("join", {
          name: localStorage.getItem(STORAGE.name) || "",
          avatar: localStorage.getItem(STORAGE.avatar) || selectedAvatar,
          playerId: savedId,
          sessionToken: savedToken,
        });
      }
    };

    ws.onmessage = (event) => {
      let msg;
      try {
        msg = JSON.parse(event.data);
      } catch {
        return;
      }
      handleServerMessage(msg);
    };

    ws.onclose = () => {
      setConnUI(false);
      scheduleReconnect();
    };

    ws.onerror = () => ws.close();
  }

  function scheduleReconnect() {
    clearTimeout(reconnectTimer);
    reconnectTimer = setTimeout(connectWS, 1800);
  }

  function handleServerMessage(msg) {
    switch (msg.type) {
      case "joined":
        if (msg.payload.selfId && msg.payload.selfToken) {
          localStorage.setItem(STORAGE.playerId, msg.payload.selfId);
          localStorage.setItem(STORAGE.token, msg.payload.selfToken);
        }
        el.reconnectNote.classList.add("hidden");
        currentState = msg.payload;
        syncTimer();
        renderCurrentScreen();
        break;

      case "state":
        el.reconnectNote.classList.add("hidden");
        currentState = msg.payload;
        maybeVibrateOnTurn(currentState);
        syncTimer();
        renderCurrentScreen();
        break;

      case "error":
        el.reconnectNote.classList.add("hidden");
        showToast(msg.payload?.message || "Có lỗi xảy ra.", "error");
        break;

      case "kicked":
        localStorage.removeItem(STORAGE.playerId);
        localStorage.removeItem(STORAGE.token);
        currentState = null;
        lastVibeKey = "";
        showScreen("join");
        showToast(msg.payload?.message || "Bạn đã bị mời ra khỏi phòng.", "error");
        break;

      case "replaced":
        showToast(msg.payload?.message || "Phiên đã chuyển sang tab khác.", "error");
        break;
    }
  }

  function maybeVibrateOnTurn(s) {
    if (!s || typeof navigator.vibrate !== "function") return;
    if (s.phase === "lobby" || s.phase === "game_over") {
      lastVibeKey = "";
      return;
    }
    let key = "";
    let pattern = null;
    if (s.phase === "role_reveal" && s.selfInGame && !s.selfSeenRole) {
      key = "role_reveal";
      pattern = [100];
    } else if (s.phase === "night" && s.selfInGame && s.selfAlive && s.night && s.night.canAct && !s.night.done) {
      key = `night:${s.dayNumber}:${s.night.step}`;
      pattern = [120, 60, 120];
    } else if (s.phase === "hunter_shot" && s.selfId && s.selfId === s.pendingHunterId) {
      key = `hunter:${s.dayNumber}`;
      pattern = [200, 80, 200, 80, 300];
    } else if (s.phase === "day_vote" && s.selfInGame && s.selfAlive) {
      key = `vote:${s.dayNumber}`;
      pattern = [90, 50, 90];
    }
    if (key && key !== lastVibeKey && pattern) {
      lastVibeKey = key;
      try { navigator.vibrate(pattern); } catch (_) {}
    }
  }

  function showScreen(name) {
    el.joinScreen.classList.toggle("hidden", name !== "join");
    el.lobbyScreen.classList.toggle("hidden", name !== "lobby");
    el.gameScreen.classList.toggle("hidden", name !== "game");
  }

  function renderCurrentScreen() {
    if (!currentState || !currentState.selfId) {
      showScreen("join");
      return;
    }
    if (currentState.phase === "lobby") {
      showScreen("lobby");
      renderLobby();
    } else {
      showScreen("game");
      renderGame();
    }
  }

  function syncTimer() {
    clearInterval(localTimerHandle);
    if (!currentState) return;
    localTimeLeft = currentState.timeLeft || 0;
    updateTimerLabel();
    if (currentState.phase === "lobby" || currentState.phase === "game_over" || currentState.paused) {
      return;
    }
    if (currentState.config.gmMode !== "auto_gm") {
      return;
    }
    localTimerHandle = setInterval(() => {
      if (localTimeLeft > 0) {
        localTimeLeft--;
        updateTimerLabel();
      }
    }, 1000);
  }

  function updateTimerLabel() {
    if (!currentState) return;
    if (currentState.phase === "game_over") {
      el.gameTimer.textContent = "Hết ván";
      el.gameTimer.classList.remove("urgent");
      return;
    }
    if (currentState.config.gmMode === "human_gm") {
      el.gameTimer.textContent = "GM tay";
      el.gameTimer.classList.remove("urgent");
      return;
    }
    if (currentState.paused) {
      el.gameTimer.textContent = `⏸ ${localTimeLeft}s`;
      el.gameTimer.classList.remove("urgent");
      return;
    }
    el.gameTimer.textContent = `${localTimeLeft}s`;
    el.gameTimer.classList.toggle("urgent", localTimeLeft <= 10 && localTimeLeft > 0);
  }

  function playerNameById(id) {
    if (!currentState) return "";
    const p = currentState.players.find((x) => x.id === id);
    return p ? p.name : "Không rõ";
  }

  function deathCauseLabel(cause) {
    switch (cause) {
      case "wolf": return "Bị Sói cắn";
      case "poison": return "Bị đầu độc";
      case "lynch": return "Bị treo cổ";
      case "hunter": return "Bị Thợ săn bắn";
      default: return "Đã bị loại";
    }
  }

  function renderLobby() {
    const isHost = !!currentState.selfIsHost;
    const cfg = currentState.config;

    el.lobbyRoomCode.textContent = currentState.code || "----";
    el.playerCount.textContent = currentState.players.length;
    el.playingCountBadge.textContent = `${currentState.playingCount} người nhận vai`;

    document.querySelectorAll(".host-only").forEach((node) => {
      node.classList.toggle("hidden", !isHost);
    });
    el.hostOnlyTagGM.classList.toggle("hidden", isHost);

    el.playerList.innerHTML = "";
    let me = null;
    currentState.players.forEach((p) => {
      if (p.id === currentState.selfId) me = p;
      const li = document.createElement("li");
      li.className = "player-item" + (p.id === currentState.selfId ? " is-me" : "") + (!p.connected ? " offline" : "");

      const main = document.createElement("div");
      main.className = "player-main";
      const av = document.createElement("div");
      av.className = "player-avatar";
      av.textContent = p.avatar || "🐺";
      const textWrap = document.createElement("div");
      const nameDiv = document.createElement("div");
      nameDiv.className = "player-name";
      nameDiv.textContent = p.name + (p.id === currentState.selfId ? " (Bạn)" : "");
      const sub = document.createElement("div");
      sub.className = "player-sub";

      if (p.isHost) {
        const tag = document.createElement("span");
        tag.className = "mini-tag host";
        tag.textContent = cfg.gmMode === "human_gm" ? "HOST • Quản trò" : "HOST";
        sub.appendChild(tag);
      }
      if (!p.connected) {
        const tag = document.createElement("span");
        tag.className = "mini-tag offline";
        tag.textContent = "Mất mạng";
        sub.appendChild(tag);
      } else if (p.ready && !(p.isHost && cfg.gmMode === "human_gm")) {
        const tag = document.createElement("span");
        tag.className = "mini-tag ready";
        tag.textContent = "Sẵn sàng";
        sub.appendChild(tag);
      }

      textWrap.appendChild(nameDiv);
      textWrap.appendChild(sub);
      main.appendChild(av);
      main.appendChild(textWrap);
      li.appendChild(main);

      if (isHost && p.id !== currentState.selfId) {
        const actions = document.createElement("div");
        actions.className = "player-actions";

        const hostBtn = document.createElement("button");
        hostBtn.type = "button";
        hostBtn.className = "btn btn-ghost btn-sm";
        hostBtn.textContent = "Giao Host";
        hostBtn.addEventListener("click", () => send("transfer_host", { playerId: p.id }));

        const kickBtn = document.createElement("button");
        kickBtn.type = "button";
        kickBtn.className = "btn btn-danger-soft btn-sm";
        kickBtn.textContent = "Đá";
        kickBtn.addEventListener("click", () => send("kick_player", { playerId: p.id }));

        actions.appendChild(hostBtn);
        actions.appendChild(kickBtn);
        li.appendChild(actions);
      }
      el.playerList.appendChild(li);
    });

    const hideReady = isHost && cfg.gmMode === "human_gm";
    el.playerReadyBar.classList.toggle("hidden", hideReady);
    if (me) {
      el.btnToggleReady.textContent = me.ready ? "Hủy sẵn sàng" : "Sẵn sàng";
      el.btnToggleReady.className = me.ready ? "btn btn-secondary btn-block" : "btn btn-primary btn-block";
    }

    el.gmModeGrid.querySelectorAll(".choice-card").forEach((btn) => {
      btn.classList.toggle("active", cfg.gmMode === btn.dataset.gm);
      btn.disabled = !isHost;
    });

    el.gameModeGrid.innerHTML = "";
    (currentState.gameModes || []).forEach((m) => {
      const card = document.createElement("button");
      card.type = "button";
      card.className = "choice-card" + (cfg.gameMode === m.id ? " active" : "") + (!m.available ? " locked" : "");
      card.disabled = !m.available || !isHost;

      const head = document.createElement("div");
      head.className = "choice-head";
      const title = document.createElement("span");
      title.className = "choice-title";
      title.textContent = m.name;
      const badge = document.createElement("span");
      badge.className = "badge " + (m.available ? "badge-ok" : "badge-warn");
      badge.textContent = m.badge || (m.available ? "Sẵn sàng" : "Đang xây dựng");
      const desc = document.createElement("div");
      desc.className = "choice-desc";
      desc.textContent = m.description;

      head.appendChild(title);
      head.appendChild(badge);
      card.appendChild(head);
      card.appendChild(desc);

      if (m.available && isHost) {
        card.addEventListener("click", () => send("update_config", { gameMode: m.id }));
      }
      el.gameModeGrid.appendChild(card);
    });

    el.ruleWitchProtected.checked = !!cfg.houseRules.witchSeesProtectedTarget;
    el.ruleWitchTwo.checked = !!cfg.houseRules.witchAllowTwoPotionsPerNight;
    el.ruleRevealDeath.checked = !!cfg.houseRules.revealRoleOnDeath;
    el.ruleWitchProtected.disabled = !isHost;
    el.ruleWitchTwo.disabled = !isHost;
    el.ruleRevealDeath.disabled = !isHost;

    el.roleTotal.textContent = currentState.totalRoles;
    el.roleNeeded.textContent = currentState.playingCount;
    el.roleList.innerHTML = "";

    (currentState.classicRoles || []).forEach((rd) => {
      const count = (cfg.roleCounts && cfg.roleCounts[rd.id]) || 0;
      const item = document.createElement("div");
      item.className = "role-item" + (rd.team === "wolf" ? " wolf" : "");

      const meta = document.createElement("div");
      meta.className = "role-meta";
      const icon = document.createElement("span");
      icon.className = "role-icon";
      icon.textContent = rd.icon;
      const text = document.createElement("div");
      const name = document.createElement("div");
      name.className = "role-name";
      name.textContent = rd.name;
      const team = document.createElement("div");
      team.className = "role-team";
      team.textContent = rd.team === "wolf" ? "Phe Sói" : "Phe Dân";
      text.appendChild(name);
      text.appendChild(team);
      meta.appendChild(icon);
      meta.appendChild(text);

      const stepper = document.createElement("div");
      stepper.className = "stepper";
      const minus = document.createElement("button");
      minus.type = "button";
      minus.className = "step-btn";
      minus.textContent = "−";
      minus.disabled = !isHost || count <= 0;
      minus.addEventListener("click", () => send("update_config", { roleCounts: { [rd.id]: Math.max(0, count - 1) } }));

      const val = document.createElement("span");
      val.className = "step-val";
      val.textContent = count;

      const plus = document.createElement("button");
      plus.type = "button";
      plus.className = "step-btn";
      plus.textContent = "+";
      plus.disabled = !isHost || count >= 20;
      plus.addEventListener("click", () => send("update_config", { roleCounts: { [rd.id]: Math.min(20, count + 1) } }));

      stepper.appendChild(minus);
      stepper.appendChild(val);
      stepper.appendChild(plus);
      item.appendChild(meta);
      item.appendChild(stepper);
      el.roleList.appendChild(item);
    });

    if (currentState.totalRoles !== currentState.playingCount) {
      el.roleWarning.classList.remove("hidden");
      el.roleWarning.textContent = `Đang cấu hình ${currentState.totalRoles} vai nhưng có ${currentState.playingCount} người nhận vai. Hãy chỉnh lại hoặc bấm "Cân bằng tự động".`;
    } else {
      el.roleWarning.classList.add("hidden");
    }
    el.btnStartGame.disabled = currentState.totalRoles !== currentState.playingCount || currentState.playingCount < 3;
  }

  function renderGame() {
    const s = currentState;
    const aliveCount = s.players.filter((p) => p.inGame && p.alive).length;
    el.gameRoomCode.textContent = s.code;
    el.gameAliveMeta.textContent = `${aliveCount} người còn sống`;

    const meta = phaseHeaderMeta(s);
    el.gamePhaseIcon.textContent = meta.icon;
    el.gamePhaseTitle.textContent = meta.title;
    updateTimerLabel();

    const showCtrl = s.selfIsHost && s.phase !== "game_over";
    el.hostCtrlBar.classList.toggle("hidden", !showCtrl);
    if (showCtrl) {
      el.hostCtrlLabel.textContent = s.selfIsHumanGM ? "Quản trò (Human-GM)" : "Điều khiển Host";
      el.btnAddTime.classList.toggle("hidden", s.phase !== "day_discuss");
      el.btnTogglePause.classList.toggle("hidden", s.config.gmMode !== "auto_gm");
      el.btnTogglePause.textContent = s.paused ? "Tiếp tục" : "Tạm dừng";
    }

    const showStrip = s.selfInGame && s.selfRole && s.phase !== "role_reveal" && s.phase !== "game_over";
    el.myRoleStrip.classList.toggle("hidden", !showStrip);
    if (showStrip) {
      el.myRoleStripValue.textContent = peekingRole
        ? `${s.selfRole.icon} ${s.selfRole.name} ${s.selfAlive ? "" : "(Đã loại)"}`
        : "🔒 Chạm giữ nút bên phải để xem";
    }

    el.gameContent.innerHTML = "";
    switch (s.phase) {
      case "role_reveal": renderRoleReveal(el.gameContent); break;
      case "night": renderNightPhase(el.gameContent); break;
      case "morning":
      case "vote_result": renderAnnouncement(el.gameContent); break;
      case "hunter_shot": renderHunterShot(el.gameContent); break;
      case "day_discuss": renderDayDiscuss(el.gameContent); break;
      case "day_vote": renderDayVote(el.gameContent); break;
      case "game_over": renderGameOver(el.gameContent); break;
    }

    const showGM = s.selfIsHumanGM && s.phase !== "game_over";
    el.gmPanel.classList.toggle("hidden", !showGM);
    if (showGM) renderGMPanel();
  }

  function phaseHeaderMeta(s) {
    switch (s.phase) {
      case "role_reveal": return { icon: "🃏", title: "Xem vai trò bí mật" };
      case "night": return { icon: "🌙", title: `Đêm ${s.dayNumber}` };
      case "morning": return { icon: "☀️", title: `Sáng ngày ${s.dayNumber}` };
      case "hunter_shot": return { icon: "🏹", title: "Phát súng Thợ săn" };
      case "day_discuss": return { icon: "💬", title: `Thảo luận ngày ${s.dayNumber}` };
      case "day_vote": return { icon: "⚖️", title: `Bỏ phiếu ngày ${s.dayNumber}` };
      case "vote_result": return { icon: "📜", title: "Kết quả bỏ phiếu" };
      case "game_over": return { icon: "🏆", title: "Kết thúc ván đấu" };
      default: return { icon: "🐺", title: "Ma Sói LAN" };
    }
  }

  function renderRoleReveal(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";

    if (s.selfIsHumanGM) {
      card.innerHTML = `<div class="card-header"><h2>Chờ người chơi xem vai</h2><span class="badge badge-warn">Human-GM</span></div>
      <p class="hint">Khi mọi người đã nhớ vai trò, hãy bấm <strong>Bước tiếp →</strong> để bắt đầu Đêm 1.</p>`;
      container.appendChild(card);
      return;
    }

    const r = s.selfRole;
    const reveal = document.createElement("div");
    reveal.className = "reveal-card";
    reveal.innerHTML = `
      <div class="reveal-icon">🃏</div>
      <div class="reveal-title">Chạm và giữ để xem vai trò</div>
      <div class="reveal-desc">Thả tay ra để che bài lại ngay, tránh người ngồi cạnh nhìn thấy.</div>
    `;

    const show = () => {
      if (!r) return;
      reveal.classList.add("revealed");
      reveal.innerHTML = `
        <div class="reveal-icon">${r.icon}</div>
        <div class="reveal-title">${r.name}</div>
        <div class="badge ${r.team === "wolf" ? "badge-wolf" : "badge-ok"}" style="margin-top:8px;">
          ${r.team === "wolf" ? "Phe Ma Sói" : "Phe Dân làng"}
        </div>
        <div class="reveal-desc">${r.description}</div>
      `;
    };
    const hide = () => {
      reveal.classList.remove("revealed");
      reveal.innerHTML = `
        <div class="reveal-icon">🃏</div>
        <div class="reveal-title">Chạm và giữ để xem vai trò</div>
        <div class="reveal-desc">Thả tay ra để che bài lại ngay, tránh người ngồi cạnh nhìn thấy.</div>
      `;
    };

    reveal.addEventListener("pointerdown", show);
    reveal.addEventListener("pointerup", hide);
    reveal.addEventListener("pointerleave", hide);
    reveal.addEventListener("pointercancel", hide);

    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = s.selfSeenRole ? "btn btn-secondary btn-block" : "btn btn-primary btn-block";
    btn.disabled = s.selfSeenRole;
    btn.textContent = s.selfSeenRole ? "✓ Đã sẵn sàng — đang chờ người khác" : "Tôi đã nhớ vai trò";
    btn.addEventListener("click", () => send("role_seen"));

    card.appendChild(reveal);
    card.appendChild(btn);
    container.appendChild(card);
  }

  function renderNightPhase(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";

    if (s.selfIsHumanGM) {
      card.innerHTML = `<div class="card-header"><h2>${s.nightStep === "bodyguard" ? "🛡️ Bảo vệ" : s.nightStep === "werewolf" ? "🐺 Ma Sói" : s.nightStep === "witch" ? "🧙‍♀️ Phù thủy" : "🔮 Tiên tri"} đang thức dậy</h2><span class="badge badge-warn">Đêm ${s.dayNumber}</span></div>
      <p class="subtitle">Theo dõi lựa chọn trực tiếp bên dưới Bảng Quản trò, xong bấm <strong>Bước tiếp →</strong>.</p>`;
      container.appendChild(card);
      return;
    }

    const nv = s.night;
    if (!s.selfAlive) {
      card.innerHTML = `<div class="card-header"><h2>👻 Bạn đã bị loại</h2><span class="badge badge-muted">Chế độ theo dõi</span></div>
      <p class="subtitle">Hãy giữ im lặng trong đêm để không lộ thông tin cho người còn sống.</p>`;
      container.appendChild(card);
      return;
    }

    if (!nv || !nv.canAct) {
      const wrap = document.createElement("div");
      wrap.innerHTML = `<div class="card-header"><h2>🌙 Màn đêm yên tĩnh</h2><span class="badge badge-muted">Chưa tới lượt</span></div>
      <p class="subtitle">Giữ màn hình tối và có thể bấm nút bên dưới để đồng bộ thao tác với mọi người (chống lộ vai).</p>`;
      const ackBtn = document.createElement("button");
      ackBtn.type = "button";
      ackBtn.className = "btn btn-secondary btn-block";
      ackBtn.style.marginTop = "12px";
      ackBtn.disabled = !!(nv && nv.acked);
      ackBtn.textContent = nv && nv.acked ? "✓ Đã xác nhận ngủ yên" : "Xác nhận ngủ yên (chống lộ)";
      ackBtn.addEventListener("click", () => send("night_action", { action: "ack" }));
      wrap.appendChild(ackBtn);
      card.appendChild(wrap);
      container.appendChild(card);
      return;
    }

    const head = document.createElement("div");
    head.className = "card-header";
    head.innerHTML = `<h2>${nv.stepTitle}</h2><span class="badge ${nv.done ? "badge-ok" : "badge-info"}">${nv.done ? "Đã chọn" : "Lượt của bạn"}</span>`;
    card.appendChild(head);

    const alivePlayers = s.players.filter((p) => p.inGame && p.alive);

    if (nv.step === "bodyguard") {
      const p = document.createElement("p");
      p.className = "subtitle";
      p.textContent = nv.lastProtectedId
        ? `Chọn 1 người bảo vệ (không được chọn lại ${playerNameById(nv.lastProtectedId)}).`
        : "Chọn 1 người để bảo vệ khỏi Sói cắn đêm nay.";
      card.appendChild(p);

      const grid = buildTargetGrid(alivePlayers, {
        selectedId: nv.selectedTargetId,
        isDisabled: (target) => target.id === nv.lastProtectedId,
        subText: (target) => target.id === nv.lastProtectedId ? "Đêm trước đã BV" : (target.id === s.selfId ? "Bản thân" : ""),
        onPick: (target) => send("night_action", { action: "target", targetId: target.id }),
      });
      card.appendChild(grid);

      const skipBtn = document.createElement("button");
      skipBtn.type = "button";
      skipBtn.className = "btn btn-ghost btn-block";
      skipBtn.textContent = "Bỏ qua lượt bảo vệ";
      skipBtn.addEventListener("click", () => send("night_action", { action: "skip" }));
      card.appendChild(skipBtn);
    } else if (nv.step === "werewolf") {
      const teammates = alivePlayers.filter((x) => x.isTeammate).map((x) => x.name);
      const p = document.createElement("p");
      p.className = "subtitle";
      p.textContent = teammates.length > 0
        ? `Đồng đội Sói: ${teammates.join(", ")}. Cùng chọn 1 người để cắn!`
        : "Chọn 1 người để cắn đêm nay.";
      card.appendChild(p);

      const grid = buildTargetGrid(alivePlayers, {
        selectedId: nv.selectedTargetId,
        isDisabled: () => false,
        subText: (target) => {
          const voters = Object.entries(nv.wolfVotes || {})
            .filter(([, tid]) => tid === target.id)
            .map(([wid]) => playerNameById(wid));
          if (voters.length > 0) return `Sói chọn: ${voters.join(", ")}`;
          return target.isTeammate ? "Đồng đội Sói" : (target.id === s.selfId ? "Bản thân" : "");
        },
        onPick: (target) => send("night_action", { action: "target", targetId: target.id }),
      });
      card.appendChild(grid);

      const skipBtn = document.createElement("button");
      skipBtn.type = "button";
      skipBtn.className = "btn btn-ghost btn-block";
      skipBtn.textContent = "Không cắn ai đêm nay";
      skipBtn.addEventListener("click", () => send("night_action", { action: "skip" }));
      card.appendChild(skipBtn);
    } else if (nv.step === "witch") {
      const twoAllowed = !!s.config.houseRules.witchAllowTwoPotionsPerNight;
      const callout = document.createElement("div");
      callout.className = nv.witchAttackTarget ? "callout danger" : "callout";
      callout.innerHTML = nv.witchAttackTarget
        ? `Đêm nay <strong>${nv.witchAttackName}</strong> đang bị Ma Sói tấn công.`
        : "Đêm nay không thấy ai bị Ma Sói tấn công.";
      card.appendChild(callout);

      const healRow = document.createElement("div");
      healRow.className = "action-row";
      const healBtn = document.createElement("button");
      healBtn.type = "button";
      healBtn.className = nv.witchHealPicked ? "btn btn-ok btn-block" : "btn btn-secondary btn-block";
      healBtn.disabled = !nv.witchHasHeal || !nv.witchAttackTarget || (!twoAllowed && !!nv.witchPoisonId);
      healBtn.textContent = !nv.witchHasHeal
        ? "💚 Đã hết Bình Cứu"
        : nv.witchHealPicked
          ? `✓ Đang dùng Bình Cứu cho ${nv.witchAttackName} (chạm để hủy)`
          : nv.witchAttackTarget
            ? `💚 Dùng Bình Cứu cho ${nv.witchAttackName}`
            : "💚 Không có ai để cứu";
      healBtn.addEventListener("click", () => send("night_action", { action: "heal" }));
      healRow.appendChild(healBtn);
      card.appendChild(healRow);

      const poisonLabel = document.createElement("div");
      poisonLabel.className = "field-label";
      poisonLabel.textContent = !nv.witchHasPoison
        ? "☠️ Đã hết Bình Độc"
        : (!twoAllowed && nv.witchHealPicked)
          ? "☠️ Đã dùng Bình Cứu — luật nhóm chỉ cho 1 bình/đêm"
          : "☠️ Chọn 1 người để dùng Bình Độc (tùy chọn)";
      card.appendChild(poisonLabel);

      if (nv.witchHasPoison && (twoAllowed || !nv.witchHealPicked)) {
        const grid = buildTargetGrid(alivePlayers, {
          selectedId: nv.witchPoisonId,
          isDisabled: () => false,
          subText: (target) => target.id === nv.witchPoisonId ? "Sẽ bị đầu độc" : "",
          onPick: (target) => send("night_action", { action: "poison", targetId: target.id }),
        });
        card.appendChild(grid);
      }

      const doneBtn = document.createElement("button");
      doneBtn.type = "button";
      doneBtn.className = "btn btn-primary btn-block";
      doneBtn.style.marginTop = "10px";
      doneBtn.textContent = nv.done ? "✓ Đã xong lượt Phù thủy" : "Hoàn tất lượt Phù thủy";
      doneBtn.addEventListener("click", () => send("night_action", { action: "done" }));
      card.appendChild(doneBtn);
    } else if (nv.step === "seer") {
      if (nv.seerResultName) {
        const res = document.createElement("div");
        res.className = nv.seerResultTeam === "wolf" ? "callout danger" : "callout ok";
        res.innerHTML = `Kết quả soi <strong>${nv.seerResultName}</strong>: <strong>${nv.seerResultTeam === "wolf" ? "🐺 Phe Ma Sói" : "🏡 Phe Dân làng"}</strong>`;
        card.appendChild(res);

        const doneBtn = document.createElement("button");
        doneBtn.type = "button";
        doneBtn.className = "btn btn-primary btn-block";
        doneBtn.textContent = "Đã xem kết quả";
        doneBtn.addEventListener("click", () => send("night_action", { action: "done" }));
        card.appendChild(doneBtn);
      } else {
        const p = document.createElement("p");
        p.className = "subtitle";
        p.textContent = "Chọn 1 người để soi xem thuộc Phe Sói hay Phe Dân.";
        card.appendChild(p);

        const grid = buildTargetGrid(alivePlayers, {
          selectedId: nv.selectedTargetId,
          isDisabled: (target) => target.id === s.selfId,
          subText: (target) => target.id === s.selfId ? "Bản thân" : "",
          onPick: (target) => send("night_action", { action: "target", targetId: target.id }),
        });
        card.appendChild(grid);

        const skipBtn = document.createElement("button");
        skipBtn.type = "button";
        skipBtn.className = "btn btn-ghost btn-block";
        skipBtn.textContent = "Bỏ qua lượt soi";
        skipBtn.addEventListener("click", () => send("night_action", { action: "skip" }));
        card.appendChild(skipBtn);
      }
    }

    container.appendChild(card);
  }

  function renderAnnouncement(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";
    const hasDeaths = s.announcement.deaths && s.announcement.deaths.length > 0;
    card.innerHTML = `
      <div class="card-header"><h2>${s.announcement.title || "Thông báo"}</h2></div>
      <div class="callout ${hasDeaths ? "danger" : "ok"}">${s.announcement.summary || ""}</div>
      ${renderAliveStripHTML(s)}
    `;
    container.appendChild(card);
  }

  function renderHunterShot(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";
    const isHunter = s.selfId === s.pendingHunterId;

    if (!isHunter) {
      card.innerHTML = `
        <div class="card-header"><h2>🏹 Thợ săn đang chọn mục tiêu</h2><span class="badge badge-warn">Chờ bắn</span></div>
        <p class="subtitle"><strong>${playerNameById(s.pendingHunterId)}</strong> đã ngã xuống và đang nhắm bắn kéo theo 1 người...</p>
      `;
      container.appendChild(card);
      return;
    }

    card.innerHTML = `
      <div class="card-header"><h2>🏹 Phát súng cuối cùng!</h2><span class="badge badge-wolf">Lượt của bạn</span></div>
      <p class="subtitle">Chọn 1 người để kéo theo cùng bạn rời khỏi làng.</p>
    `;
    const alive = s.players.filter((p) => p.inGame && p.alive);
    const grid = buildTargetGrid(alive, {
      selectedId: "",
      isDisabled: () => false,
      subText: () => "",
      onPick: (target) => send("hunter_shot", { targetId: target.id }),
    });
    card.appendChild(grid);

    const skipBtn = document.createElement("button");
    skipBtn.type = "button";
    skipBtn.className = "btn btn-ghost btn-block";
    skipBtn.textContent = "Không bắn ai";
    skipBtn.addEventListener("click", () => send("hunter_shot", { targetId: "skip" }));
    card.appendChild(skipBtn);

    container.appendChild(card);
  }

  function renderDayDiscuss(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";
    card.innerHTML = `
      <div class="card-header">
        <h2>💬 Thảo luận ngày ${s.dayNumber}</h2>
        <span class="badge badge-info">Nói chuyện trực tiếp</span>
      </div>
      <div class="callout">${s.announcement.summary || "Mọi người cùng thảo luận để tìm ra Ma Sói!"}</div>
      ${renderAliveStripHTML(s)}
    `;
    container.appendChild(card);
  }

  function renderDayVote(container) {
    const s = currentState;
    const vs = s.votes || { votes: {}, counts: {}, voters: {}, myVote: "" };
    const card = document.createElement("section");
    card.className = "card";

    const head = document.createElement("div");
    head.className = "card-header";
    head.innerHTML = `<h2>⚖️ Bỏ phiếu treo cổ</h2><span class="badge badge-warn">Công khai</span>`;
    card.appendChild(head);

    if (!s.selfInGame || !s.selfAlive) {
      const note = document.createElement("p");
      note.className = "subtitle";
      note.textContent = s.selfIsHumanGM
        ? "Theo dõi phiếu bầu trực tiếp bên dưới. Khi xong bấm Bước tiếp →."
        : "Bạn đã bị loại nên không thể bỏ phiếu.";
      card.appendChild(note);
    }

    const alive = s.players.filter((p) => p.inGame && p.alive);
    const grid = buildTargetGrid(alive, {
      selectedId: vs.myVote,
      isDisabled: () => !s.selfInGame || !s.selfAlive,
      subText: (target) => {
        const c = (vs.counts && vs.counts[target.id]) || 0;
        const voters = (vs.voters && vs.voters[target.id]) || [];
        return c > 0 ? `${c} phiếu (${voters.join(", ")})` : "0 phiếu";
      },
      onPick: (target) => send("day_vote", { targetId: target.id }),
    });
    card.appendChild(grid);

    if (s.selfInGame && s.selfAlive) {
      const skipCount = (vs.counts && vs.counts.skip) || 0;
      const skipBtn = document.createElement("button");
      skipBtn.type = "button";
      skipBtn.className = vs.myVote === "skip" ? "btn btn-primary btn-block" : "btn btn-ghost btn-block";
      skipBtn.textContent = `Bỏ qua phiếu (${skipCount} phiếu)`;
      skipBtn.addEventListener("click", () => send("day_vote", { targetId: "skip" }));
      card.appendChild(skipBtn);
    }

    container.appendChild(card);
  }

  function renderGameOver(container) {
    const s = currentState;
    const card = document.createElement("section");
    card.className = "card";

    const banner = document.createElement("div");
    banner.className = `winner-banner ${s.winner}`;
    banner.innerHTML = `
      <div style="font-size:44px;">${s.winner === "wolf" ? "🐺" : "🏡"}</div>
      <h2>${s.winner === "wolf" ? "Phe Ma Sói thắng!" : "Phe Dân làng thắng!"}</h2>
      <p class="subtitle">${s.winnerText || ""}</p>
    `;
    card.appendChild(banner);

    const roleHead = document.createElement("h3");
    roleHead.textContent = "Lật toàn bộ vai trò";
    roleHead.style.margin = "10px 0 8px";
    roleHead.style.fontSize = "14.5px";
    card.appendChild(roleHead);

    const ul = document.createElement("ul");
    ul.className = "player-list";
    s.players.filter((p) => p.inGame).forEach((p) => {
      const li = document.createElement("li");
      li.className = "player-item" + (!p.alive ? " dead" : "");
      li.innerHTML = `
        <div class="player-main">
          <div class="player-avatar">${p.roleIcon || p.avatar}</div>
          <div>
            <div class="player-name">${p.name}</div>
            <div class="player-sub">
              <span class="mini-tag ${p.roleTeam === "wolf" ? "wolf" : "ready"}">${p.roleName || "?"}</span>
              <span class="mini-tag">${p.alive ? "Sống sót" : deathCauseLabel(p.deathCause)}</span>
            </div>
          </div>
        </div>
      `;
      ul.appendChild(li);
    });
    card.appendChild(ul);

    const logHead = document.createElement("h3");
    logHead.textContent = "Nhật ký ván đấu";
    logHead.style.margin = "16px 0 8px";
    logHead.style.fontSize = "14.5px";
    card.appendChild(logHead);

    const logList = document.createElement("ul");
    logList.className = "log-list";
    (s.logs || []).forEach((entry) => {
      const li = document.createElement("li");
      li.textContent = `[N${entry.day} • ${entry.phase}] ${entry.message}`;
      logList.appendChild(li);
    });
    card.appendChild(logList);

    if (s.selfIsHost) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "btn btn-primary btn-block";
      btn.style.marginTop = "14px";
      btn.textContent = "Chơi ván mới (về sảnh chờ)";
      btn.addEventListener("click", () => send("new_round"));
      card.appendChild(btn);
    }

    container.appendChild(card);
  }

  function renderGMPanel() {
    const s = currentState;
    if (s.phase === "night" && s.gmNight) {
      const gn = s.gmNight;
      el.gmNightStatus.classList.remove("hidden");
      el.gmNightStatus.innerHTML = `
        <div>🛡️ Bảo vệ: <strong>${gn.bodyguardTarget ? playerNameById(gn.bodyguardTarget) : "chưa chọn"}</strong></div>
        <div>🐺 Sói cắn: <strong>${gn.wolfTarget ? playerNameById(gn.wolfTarget) : "chưa chọn"}</strong></div>
        <div>🧙‍♀️ Phù thủy: <strong>${gn.witchHealUsed ? "Dùng Cứu" : "Không cứu"}</strong> • Độc: <strong>${gn.witchPoisonId ? playerNameById(gn.witchPoisonId) : "Không"}</strong></div>
        <div>🔮 Tiên tri soi: <strong>${gn.seerTarget ? `${playerNameById(gn.seerTarget)} (${gn.seerResultTeam === "wolf" ? "Sói" : "Dân"})` : "chưa soi"}</strong></div>
      `;
    } else {
      el.gmNightStatus.classList.add("hidden");
    }

    el.gmPlayerList.innerHTML = "";
    s.players.filter((p) => p.inGame).forEach((p) => {
      const li = document.createElement("li");
      li.className = "player-item" + (!p.alive ? " dead" : "");
      li.innerHTML = `
        <div class="player-main">
          <div class="player-avatar">${p.roleIcon || p.avatar}</div>
          <div>
            <div class="player-name">${p.name}</div>
            <div class="player-sub">
              <span class="mini-tag ${p.roleTeam === "wolf" ? "wolf" : "ready"}">${p.roleName || "?"}</span>
              <span class="mini-tag">${p.alive ? "Còn sống" : deathCauseLabel(p.deathCause)}</span>
              ${s.phase === "role_reveal" && p.seenRole ? '<span class="mini-tag ready">Đã xem vai</span>' : ""}
            </div>
          </div>
        </div>
      `;
      el.gmPlayerList.appendChild(li);
    });

    el.gmLogList.innerHTML = "";
    (s.logs || []).slice(-12).reverse().forEach((entry) => {
      const li = document.createElement("li");
      li.textContent = `[N${entry.day} • ${entry.phase}] ${entry.message}`;
      el.gmLogList.appendChild(li);
    });
  }

  function buildTargetGrid(players, opts) {
    const grid = document.createElement("div");
    grid.className = "target-grid";
    players.forEach((p) => {
      const btn = document.createElement("button");
      btn.type = "button";
      const isSelected = opts.selectedId === p.id;
      btn.className = "target-btn" + (isSelected ? " selected" : "");
      btn.disabled = opts.isDisabled(p);

      const av = document.createElement("span");
      av.style.fontSize = "22px";
      av.textContent = p.avatar || "🐺";

      const info = document.createElement("div");
      info.className = "target-btn-info";
      const name = document.createElement("div");
      name.className = "target-btn-name";
      name.textContent = p.name;
      const subText = opts.subText(p);
      info.appendChild(name);
      if (subText) {
        const sub = document.createElement("div");
        sub.className = "target-btn-sub";
        sub.textContent = subText;
        info.appendChild(sub);
      }
      btn.appendChild(av);
      btn.appendChild(info);
      btn.addEventListener("click", () => opts.onPick(p));
      grid.appendChild(btn);
    });
    return grid;
  }

  function renderAliveStripHTML(s) {
    const items = s.players.filter((p) => p.inGame).map((p) => {
      const rolePart = p.roleName ? ` (${p.roleIcon} ${p.roleName})` : "";
      return `<li class="player-item ${!p.alive ? "dead" : ""}">
        <div class="player-main">
          <div class="player-avatar">${p.avatar || "🐺"}</div>
          <div>
            <div class="player-name">${p.name}${rolePart}</div>
            <div class="player-sub">
              <span class="mini-tag ${p.alive ? "ready" : "offline"}">${p.alive ? "Còn sống" : deathCauseLabel(p.deathCause)}</span>
            </div>
          </div>
        </div>
      </li>`;
    }).join("");
    return `<ul class="player-list" style="margin-top:10px;">${items}</ul>`;
  }

  function pushHouseRules() {
    if (!currentState || !currentState.selfIsHost) return;
    send("update_config", {
      houseRules: {
        witchSeesProtectedTarget: el.ruleWitchProtected.checked,
        witchAllowTwoPotionsPerNight: el.ruleWitchTwo.checked,
        revealRoleOnDeath: el.ruleRevealDeath.checked,
      },
    });
  }

  async function copyLANURL() {
    const url = activeLANURL || el.lanURLText.textContent;
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      showToast("Đã copy đường dẫn phòng LAN!", "ok");
    } catch {
      showToast(url);
    }
  }

  el.playerName.value = localStorage.getItem(STORAGE.name) || "";
  renderAvatarPicker(el.avatarPicker, selectedAvatar, (emoji) => (selectedAvatar = emoji));

  el.joinForm.addEventListener("submit", (e) => {
    e.preventDefault();
    const name = el.playerName.value.trim();
    if (!name) {
      showToast("Vui lòng nhập tên hiển thị.", "error");
      return;
    }
    localStorage.setItem(STORAGE.name, name);
    localStorage.setItem(STORAGE.avatar, selectedAvatar);
    send("join", {
      name,
      avatar: selectedAvatar,
      playerId: localStorage.getItem(STORAGE.playerId) || "",
      sessionToken: localStorage.getItem(STORAGE.token) || "",
    });
  });

  el.btnToggleReady.addEventListener("click", () => send("toggle_ready"));
  el.gmModeGrid.querySelectorAll(".choice-card").forEach((btn) => {
    btn.addEventListener("click", () => {
      if (!currentState || !currentState.selfIsHost) return;
      send("update_config", { gmMode: btn.dataset.gm });
    });
  });

  el.ruleWitchProtected.addEventListener("change", pushHouseRules);
  el.ruleWitchTwo.addEventListener("change", pushHouseRules);
  el.ruleRevealDeath.addEventListener("change", pushHouseRules);
  el.btnAutoBalance.addEventListener("click", () => send("auto_balance"));
  el.btnStartGame.addEventListener("click", () => send("start_game"));

  el.btnAdvancePhase.addEventListener("click", () => send("advance_phase"));
  el.btnTogglePause.addEventListener("click", () => send("toggle_pause"));
  el.btnAddTime.addEventListener("click", () => send("add_time", { seconds: 30 }));

  const startPeek = () => {
    peekingRole = true;
    if (currentState && currentState.selfRole) {
      el.myRoleStripValue.textContent = `${currentState.selfRole.icon} ${currentState.selfRole.name} ${currentState.selfAlive ? "" : "(Đã loại)"}`;
    }
  };
  const stopPeek = () => {
    peekingRole = false;
    el.myRoleStripValue.textContent = "🔒 Chạm giữ nút bên phải để xem";
  };
  el.btnPeekRole.addEventListener("pointerdown", startPeek);
  el.btnPeekRole.addEventListener("pointerup", stopPeek);
  el.btnPeekRole.addEventListener("pointerleave", stopPeek);
  el.btnPeekRole.addEventListener("pointercancel", stopPeek);

  el.lanURLSelect.addEventListener("change", (e) => updateQR(e.target.value));
  el.btnCopyURL.addEventListener("click", copyLANURL);
  el.btnCopyURLModal.addEventListener("click", copyLANURL);
  el.btnShowQR.addEventListener("click", () => el.qrModal.classList.remove("hidden"));

  el.btnEditProfile.addEventListener("click", () => {
    if (!currentState) return;
    const me = currentState.players.find((p) => p.id === currentState.selfId);
    el.editNameInput.value = me ? me.name : localStorage.getItem(STORAGE.name) || "";
    editAvatar = me ? me.avatar : selectedAvatar;
    renderAvatarPicker(el.editAvatarPicker, editAvatar, (emoji) => (editAvatar = emoji));
    el.profileModal.classList.remove("hidden");
  });

  el.profileForm.addEventListener("submit", (e) => {
    e.preventDefault();
    const name = el.editNameInput.value.trim();
    if (!name) return;
    localStorage.setItem(STORAGE.name, name);
    localStorage.setItem(STORAGE.avatar, editAvatar);
    selectedAvatar = editAvatar;
    send("update_profile", { name, avatar: editAvatar });
    el.profileModal.classList.add("hidden");
  });

  document.querySelectorAll("[data-close-modal]").forEach((node) => {
    node.addEventListener("click", () => {
      const modal = $(node.getAttribute("data-close-modal"));
      if (modal) modal.classList.add("hidden");
    });
  });

  fetchServerInfo();
  connectWS();
})();
