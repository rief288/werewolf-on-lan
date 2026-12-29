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

  const $ = (id) => document.getElementById(id);

  const el = {
    toast: $("toast"),
    joinScreen: $("join-screen"),
    lobbyScreen: $("lobby-screen"),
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
    hostStartBar: $("host-start-bar"),
    btnStartGame: $("btn-start-game"),
    startHint: $("start-hint"),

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
    toastTimer = setTimeout(() => {
      el.toast.classList.add("hidden");
    }, 3000);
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
    } catch (_) {
      // Sẽ thử lại khi WS kết nối lại.
    }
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

    ws.onerror = () => {
      ws.close();
    };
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
        showLobby();
        renderState();
        break;

      case "state":
        el.reconnectNote.classList.add("hidden");
        currentState = msg.payload;
        if (currentState.selfId) {
          showLobby();
        }
        renderState();
        break;

      case "error":
        el.reconnectNote.classList.add("hidden");
        showToast(msg.payload?.message || "Có lỗi xảy ra.", "error");
        break;

      case "kicked":
        localStorage.removeItem(STORAGE.playerId);
        localStorage.removeItem(STORAGE.token);
        currentState = null;
        showJoin();
        showToast(msg.payload?.message || "Bạn đã bị mời ra khỏi phòng.", "error");
        break;

      case "replaced":
        showToast(msg.payload?.message || "Phiên đã chuyển sang tab khác.", "error");
        break;
    }
  }

  function showLobby() {
    el.joinScreen.classList.add("hidden");
    el.lobbyScreen.classList.remove("hidden");
  }

  function showJoin() {
    el.lobbyScreen.classList.add("hidden");
    el.joinScreen.classList.remove("hidden");
  }

  function renderState() {
    if (!currentState) return;
    const isHost = !!currentState.selfIsHost;
    const cfg = currentState.config;

    el.lobbyRoomCode.textContent = currentState.code || "----";
    el.playerCount.textContent = currentState.players.length;
    el.playingCountBadge.textContent = `${currentState.playingCount} người nhận vai`;

    // Host-only UI visibility.
    document.querySelectorAll(".host-only").forEach((node) => {
      node.classList.toggle("hidden", !isHost);
    });
    el.hostOnlyTagGM.classList.toggle("hidden", isHost);

    // 1) Render danh sách người chơi.
    el.playerList.innerHTML = "";
    let me = null;
    currentState.players.forEach((p) => {
      if (p.id === currentState.selfId) me = p;
      const li = document.createElement("li");
      li.className = "player-item"
        + (p.id === currentState.selfId ? " is-me" : "")
        + (!p.connected ? " offline" : "");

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
        hostBtn.addEventListener("click", () => {
          send("transfer_host", { playerId: p.id });
        });

        const kickBtn = document.createElement("button");
        kickBtn.type = "button";
        kickBtn.className = "btn btn-danger-soft btn-sm";
        kickBtn.textContent = "Đá";
        kickBtn.addEventListener("click", () => {
          send("kick_player", { playerId: p.id });
        });

        actions.appendChild(hostBtn);
        actions.appendChild(kickBtn);
        li.appendChild(actions);
      }

      el.playerList.appendChild(li);
    });

    // Nút Sẵn sàng (ẩn nếu là Host đang làm Human-GM).
    const hideReady = isHost && cfg.gmMode === "human_gm";
    el.playerReadyBar.classList.toggle("hidden", hideReady);
    if (me) {
      el.btnToggleReady.textContent = me.ready ? "Hủy sẵn sàng" : "Sẵn sàng";
      el.btnToggleReady.className = me.ready
        ? "btn btn-secondary btn-block"
        : "btn btn-primary btn-block";
    }

    // 2) Render chế độ Quản trò (Auto-GM / Human-GM).
    el.gmModeGrid.querySelectorAll(".choice-card").forEach((btn) => {
      const mode = btn.dataset.gm;
      btn.classList.toggle("active", cfg.gmMode === mode);
      btn.disabled = !isHost;
    });

    // 3) Render 5 thẻ Chế độ chơi.
    el.gameModeGrid.innerHTML = "";
    (currentState.gameModes || []).forEach((m) => {
      const card = document.createElement("button");
      card.type = "button";
      const isActive = cfg.gameMode === m.id;
      card.className = "choice-card"
        + (isActive ? " active" : "")
        + (!m.available ? " locked" : "");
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
        card.addEventListener("click", () => {
          send("update_config", { gameMode: m.id });
        });
      }
      el.gameModeGrid.appendChild(card);
    });

    // 4) Render 3 tùy chọn Luật nhóm.
    el.ruleWitchProtected.checked = !!cfg.houseRules.witchSeesProtectedTarget;
    el.ruleWitchTwo.checked = !!cfg.houseRules.witchAllowTwoPotionsPerNight;
    el.ruleRevealDeath.checked = !!cfg.houseRules.revealRoleOnDeath;
    el.ruleWitchProtected.disabled = !isHost;
    el.ruleWitchTwo.disabled = !isHost;
    el.ruleRevealDeath.disabled = !isHost;

    // 5) Render bộ 6 vai trò cơ bản.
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
      name.textContent = rd.Name || rd.name;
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
      minus.addEventListener("click", () => {
        send("update_config", { roleCounts: { [rd.id]: Math.max(0, count - 1) } });
      });

      const val = document.createElement("span");
      val.className = "step-val";
      val.textContent = count;

      const plus = document.createElement("button");
      plus.type = "button";
      plus.className = "step-btn";
      plus.textContent = "+";
      plus.disabled = !isHost || count >= 20;
      plus.addEventListener("click", () => {
        send("update_config", { roleCounts: { [rd.id]: Math.min(20, count + 1) } });
      });

      stepper.appendChild(minus);
      stepper.appendChild(val);
      stepper.appendChild(plus);
      item.appendChild(meta);
      item.appendChild(stepper);
      el.roleList.appendChild(item);
    });

    if (currentState.totalRoles !== currentState.playingCount) {
      el.roleWarning.classList.remove("hidden");
      el.roleWarning.textContent =
        `Đang cấu hình ${currentState.totalRoles} vai trò nhưng có ${currentState.playingCount} người nhận vai. Hãy chỉnh lại hoặc bấm "Cân bằng tự động".`;
    } else {
      el.roleWarning.classList.add("hidden");
    }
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

  // ---------- EVENTS ----------
  el.playerName.value = localStorage.getItem(STORAGE.name) || "";
  renderAvatarPicker(el.avatarPicker, selectedAvatar, (emoji) => {
    selectedAvatar = emoji;
  });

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

  el.btnStartGame.addEventListener("click", () => {
    showToast("Sảnh chờ M1 đã sẵn sàng! Vòng lặp Đêm/Ngày sẽ được nối ở Milestone 2.", "ok");
  });

  el.lanURLSelect.addEventListener("change", (e) => updateQR(e.target.value));
  el.btnCopyURL.addEventListener("click", copyLANURL);
  el.btnCopyURLModal.addEventListener("click", copyLANURL);

  el.btnShowQR.addEventListener("click", () => {
    el.qrModal.classList.remove("hidden");
  });

  el.btnEditProfile.addEventListener("click", () => {
    if (!currentState) return;
    const me = currentState.players.find((p) => p.id === currentState.selfId);
    el.editNameInput.value = me ? me.name : localStorage.getItem(STORAGE.name) || "";
    editAvatar = me ? me.avatar : selectedAvatar;
    renderAvatarPicker(el.editAvatarPicker, editAvatar, (emoji) => {
      editAvatar = emoji;
    });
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
      const targetId = node.getAttribute("data-close-modal");
      const modal = $(targetId);
      if (modal) modal.classList.add("hidden");
    });
  });

  // Khởi động.
  fetchServerInfo();
  connectWS();
})();
