(() => {
  const code = location.pathname.split('/').filter(Boolean).pop().toUpperCase();
  const params = new URLSearchParams(location.search);
  const host = params.get('host') || '';
  const autoStart = params.get('auto') === '1';
  let autoStarted = false;
  const $ = id => document.getElementById(id);
  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  let view = null;
  let lastFeed = [];
  let soundOn = true;
  let winnerShown = false;
  let intermissionShown = false;
  let lastService = 0;
  let lastPhase = '';
  const orderEls = new Map();
  const prevCoins = new Map();
  document.title = code + ' - cooKINGS table';
  $('phaseLabel').textContent = 'Connecting…';

  // --- sounds: synthesized with Web Audio, no files needed ---
  let ctx = null;
  function audio() {
    if (!ctx) {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (AC) ctx = new AC();
    }
    if (ctx && ctx.state === 'suspended') ctx.resume();
    return ctx;
  }
  function tone(freq, dur, type = 'sine', gain = 0.12, delay = 0) {
    if (!soundOn) return;
    const c = audio();
    if (!c) return;
    const t = c.currentTime + delay;
    const o = c.createOscillator();
    const g = c.createGain();
    o.type = type;
    o.frequency.value = freq;
    g.gain.setValueAtTime(gain, t);
    g.gain.exponentialRampToValueAtTime(0.001, t + dur);
    o.connect(g).connect(c.destination);
    o.start(t);
    o.stop(t + dur);
  }
  const SOUNDS = {
    delivered: () => { tone(660, .12); tone(880, .16, 'sine', .12, .09); tone(1320, .22, 'sine', .1, .18); },
    failed: () => { tone(220, .22, 'sawtooth', .1); tone(165, .3, 'sawtooth', .1, .12); },
    newOrder: () => { tone(520, .1); tone(780, .14, 'sine', .1, .08); },
    vote: () => { tone(440, .12, 'triangle'); tone(440, .12, 'triangle', .1, .18); },
    reveal: () => { tone(330, .18, 'triangle', .1); },
    gameOver: () => { [523, 659, 784, 1047].forEach((f, i) => tone(f, .35, 'sine', .12, i * .14)); },
  };
  document.addEventListener('click', () => audio(), { once: true });
  $('sound').onclick = () => {
    soundOn = !soundOn;
    $('sound').textContent = soundOn ? '🔊' : '🔇';
  };

  function newFeedLines(feed) {
    if (!lastFeed.length) {
      lastFeed = feed;
      return [];
    }
    const last = lastFeed[lastFeed.length - 1];
    const i = feed.lastIndexOf(last);
    const fresh = i >= 0 ? feed.slice(i + 1) : feed;
    lastFeed = feed;
    return fresh;
  }

  function feedSounds(lines) {
    let played = 0;
    for (const line of lines) {
      if (played >= 2) break;
      let s = null;
      if (line.includes('GAME OVER')) s = 'gameOver';
      else if (line.includes('delivered')) s = 'delivered';
      else if (line.includes('failed')) s = 'failed';
      else if (line.startsWith('New order')) s = 'newOrder';
      else if (line.startsWith('VOTE')) s = 'vote';
      else if (line.includes(' was ')) s = 'reveal';
      if (s) { SOUNDS[s](); played++; }
    }
  }

  // --- join link and QR ---
  $('code').textContent = code;
  const onLocalhost = ['localhost', '127.0.0.1', '::1'].includes(location.hostname);
  async function setupJoin() {
    let origin = location.origin;
    if (onLocalhost) {
      try {
        const info = await fetch('/api/info').then(r => r.json());
        if (info.lanOrigin) origin = info.lanOrigin;
      } catch (_) { /* keep localhost */ }
    }
    const url = origin + '/room/' + code;
    $('joinUrl').innerHTML = `<a href="${esc(url)}" target="_blank">${esc(url)}</a>`;
    if (onLocalhost && origin === location.origin) {
      $('qr').hidden = true;
      $('joinUrl').innerHTML +=
        '<div class="burn" style="margin-top:8px">Phones cannot reach localhost. Open this table page through your computer LAN address - or join from another browser tab on this machine.</div>';
    } else {
      $('qr').hidden = false;
      $('qr').src = '/qr?data=' + encodeURIComponent(url);
    }
  }
  setupJoin();

  const es = new EventSource(`/api/rooms/${code}/events`);
  es.onmessage = ev => {
    view = JSON.parse(ev.data);
    render();
  };
  let roomLost = false;
  es.onerror = async () => {
    if (roomLost) return;
    try {
      const res = await fetch(`/api/rooms/${code}/status`);
      if (!res.ok) {
        roomLost = true;
        $('joinUrl').innerHTML =
          '<b>Room not found.</b> It is gone (the server restarted) - create a new game from the home page.';
      }
    } catch (_) { /* offline: the stream retries by itself */ }
  };

  $('start').onclick = async () => {
    if (!autoStart && view && view.players.every(p => p.bot)) {
      if (!confirm('No players have joined - start with bots only?')) return;
    }
    const res = await fetch(`/api/rooms/${code}/start`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ hostToken: host }),
    });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      alert(data.error || 'Could not start');
    }
  };

  const playerName = id => {
    const p = view && view.players.find(p => p.id === id);
    return p ? p.name : '?';
  };

  function slots(o) {
    const parts = [];
    for (const [cat, n] of Object.entries(o.need)) {
      const have = Math.min(o.placed[cat] || 0, n);
      const src = ((window.CK_ART || {}).ingredient || {})[cat];
      parts.push(`<span class="slot ${have >= n ? 'done' : ''}">${src ? `<img src="${src}" alt="">` : ''}${have}/${n}</span>`);
    }
    for (const [cat, n] of Object.entries(o.placed)) {
      if (cat in o.need) continue;
      const src = ((window.CK_ART || {}).ingredient || {})[cat];
      parts.push(`<span class="slot wrong">${src ? `<img src="${src}" alt="">` : ''}${cat.replace(/_/g, ' ')} x${n}</span>`);
    }
    const eqSrc = ((window.CK_ART || {}).equipment || {})[o.equip || o.equipment];
    const eqAlt = !o.equip && o.equipmentAlt ? ' / ' + o.equipmentAlt.replace(/_/g, ' ') : '';
    parts.push(`<span class="slot equip ${o.equip ? 'done' : ''}">${eqSrc ? `<img src="${eqSrc}" alt="">` : ''}${(o.equip || o.equipment).replace(/_/g, ' ')}${eqAlt}${o.equip ? '' : ' ?'}</span>`);
    return parts.join('');
  }

  function floatDelta(x, y, text, down) {
    const s = document.createElement('span');
    s.className = 'fx-delta' + (down ? ' down' : '');
    s.textContent = text;
    s.style.left = x + 'px';
    s.style.top = y + 'px';
    $('fx').appendChild(s);
    setTimeout(() => s.remove(), 950);
  }

  function banner(text, cls) {
    const b = document.createElement('div');
    b.className = 'fx-banner ' + cls;
    b.textContent = text;
    $('fx').appendChild(b);
    setTimeout(() => b.remove(), 1400);
  }

  const DELIVERED_QUIPS = [
    'the King weeps with joy.',
    "chef's kiss - nobody complained.",
    'plated before the hourglass noticed.',
    'the critics are stunned. The critic is the toucan.',
    'that is a Michelin star, if we had Michelins.',
    'served hot - a royal miracle.',
    'the recipe worked. Suspicious.',
    'the King has already asked for a second plate.',
    'the toucan claims it did that. It did not.',
    'someone in the pantry is crying happy tears.',
    'the plates were clean before the waiter arrived.',
    'the hourglass has been humiliated.',
    'the royal food taster survived. Barely.',
    'the saboteur is furious.',
    'a perfect plate - the King\'s fork approves.',
    'the equipment matched. The chef glowed. The tip was paid.',
    'the kitchen is briefly at peace. It will pass.',
    'dinner is served, and it only looks slightly suspicious.',
    'even the smoke alarm is impressed.',
    'the chef takes a bow. The King takes the credit.',
    'the recipe card can retire happy.',
    'someone earned a coin and a story for the grandkids.',
  ];
  const FAILED_QUIPS = [
    'it is charcoal now.',
    'the smoke alarm is the real winner.',
    'the toucan looks innocent.',
    'somewhere a fire extinguisher earned its pay.',
    'the King ordered a replacement - and a new kitchen.',
    'the hourglass wins again.',
    'technically, it is still food.',
    'the recipe has been added to the museum of regrets.',
    'the pan survived. Emotionally scarred.',
    'a moment of silence for that dish.',
    'the chef blames the stove. The stove blames the toucan.',
    "the King's dog would not eat it. The King's dog eats shoes.",
    'it was a beautiful idea.',
    'the ingredients have been returned to the world.',
    'next time: less confidence, more salt.',
    'the saboteur is taking notes.',
    'someone is going to have to explain this to the King.',
    'the plate is now a modern art exhibit.',
    'the hourglass laughed. Hourglasses do not laugh.',
    'at least nobody was poisoned. Probably.',
    'the kitchen feed has a new cautionary tale.',
    'the toucan is hiding a smile. And the salt.',
  ];
  const quip = list => list[Math.floor(Math.random() * list.length)];

  function splash(text, cls) {
    const s = document.createElement('div');
    s.className = 'fx-splash ' + (cls || '');
    s.textContent = text;
    $('fx').appendChild(s);
    setTimeout(() => s.remove(), 1600);
  }

  function confetti() {
    const colors = ['#f5b942', '#3b7fd4', '#4caf7d', '#e05a4f', '#9a7bd8', '#d86ba8'];
    let html = '';
    for (let i = 0; i < 70; i++) {
      const left = Math.random() * 100;
      const delay = Math.random() * 2;
      const dur = 2.2 + Math.random() * 2.2;
      const w = 5 + Math.random() * 7;
      html += `<span style="left:${left}%;background:${colors[i % colors.length]};width:${w}px;height:${w * 0.45}px;animation-delay:${delay}s;animation-duration:${dur}s"></span>`;
    }
    return html;
  }

  function render() {
    if (!view) return;
    const fresh = newFeedLines(view.feed);
    feedSounds(fresh);
    if (view.service !== lastService) {
      splash('SERVICE ' + view.service);
      lastService = view.service;
    }
    if (view.phase !== lastPhase) {
      if (view.phase === 'vote') splash('VOTE!');
      lastPhase = view.phase;
    }
    for (const line of fresh) {
      if (line.startsWith('Vote result')) {
        const caught = line.includes('caught true');
        splash(caught ? 'CAUGHT!' : 'GOT AWAY!', caught ? 'good' : 'bad');
      }
    }

    $('modeLabel').textContent = view.started ? '' : 'lobby';
    $('serviceLabel').textContent = view.started ? 'Service ' + view.service : '';
    let phase = '';
    if (view.phase === 'over') phase = 'GAME OVER';
    else if (view.phase === 'vote') phase = 'VOTE!';
    else if (view.phase === 'playing' && view.current >= 0) {
      phase = 'Turn: ' + playerName(view.current) + ' (' + Math.ceil(view.turnLeft) + 's)';
    }
    $('phaseLabel').textContent = phase;
    $('phaseLabel').classList.toggle('vote-pulse', view.phase === 'vote');

    const turnBanner = $('turnBanner');
    if (view.phase === 'playing' && view.current >= 0) {
      turnBanner.hidden = false;
      turnBanner.innerHTML =
        `<span class="avatar" style="background:hsl(${(view.current * 47) % 360} 55% 42%)">${esc((playerName(view.current) || '?').slice(0, 1).toUpperCase())}</span>` +
        ` <b>${esc(playerName(view.current))}</b> is cooking <span class="muted">· ${Math.ceil(view.turnLeft)}s</span>`;
    } else if (view.phase === 'vote') {
      turnBanner.hidden = false;
      turnBanner.innerHTML = '🗳️ <b>Vote time</b> - who is the saboteur?';
    } else if (view.phase === 'intermission') {
      turnBanner.hidden = false;
      turnBanner.innerHTML = '⏳ <b>Intermission</b> - next service soon';
    } else {
      turnBanner.hidden = true;
    }
    $('lobbyMsg').hidden = view.started;

    const windowSecs = view.turnWindow || 15;
    const progress = view.phase === 'playing' ? Math.max(0, Math.min(1, view.turnLeft / windowSecs)) : 0;
    $('turnProgress').style.width = progress * 100 + '%';
    $('turnProgress').classList.toggle('mine', view.current >= 0 && view.current === view.you);

    $('start').hidden = !(host && !view.started);
    if (autoStart && !autoStarted && !view.started) {
      autoStarted = true;
      $('start').click();
    }
    $('deckCount').textContent = view.deckCount ?? 0;
    $('orderCount').textContent = view.orderDeckCount ?? 0;
    $('discardCount').textContent = view.discardCount ?? 0;
    $('discardTop').textContent = view.discardTop || '-';

    const playersEl = $('players');
    playersEl.innerHTML = view.players
      .map(p => {
        const n = Math.min(p.hand ?? 0, 7);
        let fan = '';
        for (let i = 0; i < n; i++) fan += `<img src="/static/cardback.svg" style="--i:${i}" alt="">`;
        if ((p.hand ?? 0) > 7) fan += `<em>+${(p.hand ?? 0) - 7}</em>`;
        return `<li class="${p.id === view.current ? 'turn' : ''}">
          <span class="pinfo"><span class="avatar" style="background:hsl(${(p.id * 47) % 360} 55% 42%)">${esc((p.name || '?').slice(0, 1).toUpperCase())}</span>
          <span class="pname">${esc(p.name)}${p.bot ? ' <span class="bot">(bot)</span>' : ''}${p.out ? ' <span class="bot">(out)</span>' : ''}</span></span>
          <span class="pstats"><span class="handfan">${fan}</span><b>${p.coins ?? 0}</b></span></li>`;
      })
      .join('');
    view.players.forEach((p, i) => {
      const now = p.coins ?? 0;
      const prev = prevCoins.get(p.id);
      if (prev !== undefined && prev !== now) {
        const li = playersEl.children[i];
        if (li) {
          const r = li.getBoundingClientRect();
          floatDelta(r.right - 28, r.top, (now > prev ? '+' : '') + (now - prev), now < prev);
        }
      }
      prevCoins.set(p.id, now);
    });

    const ordersEl = $('orders');
    const seen = new Set();
    for (const o of view.orders) {
      seen.add(o.id);
      let el = orderEls.get(o.id);
      if (!el) {
        el = document.createElement('div');
        el.innerHTML = `
          <div class="orderhead">
            <b></b>
            <div class="glassbox" aria-hidden="true">
              <img class="glass" src="/art/hourglass/hourglass_1.svg" alt="">
              <span class="clock"></span>
            </div>
          </div>
          <div class="bar"><div></div></div>
          <div class="fact"></div>
          <div class="cuisine"></div>
          <div class="slots"></div>
          <div class="burn" hidden></div>`;
        el._name = o.name;
        ordersEl.appendChild(el);
        orderEls.set(o.id, el);
        el.animate(
          [{ transform: 'translateY(18px) scale(.94)', opacity: 0 }, { transform: 'none', opacity: 1 }],
          { duration: 380, easing: 'ease-out' }
        );
      }
      const time = Math.max(0, o.timeLeft);
      el.className =
        'order big-order' +
        (o.burn ? ' burning' : '') +
        (o.frozen ? ' frozen' : '') +
        (time < 10 ? ' urgent' : '');
      el.querySelector('.orderhead b').textContent = o.name;
      const clock = el.querySelector('.clock');
      clock.textContent = Math.ceil(time);
      clock.classList.toggle('hot', time < 10);
      el.querySelector('.bar div').style.width = Math.min(100, (time / 90) * 100) + '%';
      const factEl = el.querySelector('.fact');
      factEl.textContent = o.fact || '';
      factEl.hidden = !o.fact;
      el.querySelector('.cuisine').textContent = o.cuisine || '';
      const slotsEl = el.querySelector('.slots');
      const slotsHTML = slots(o);
      if (slotsEl._html !== slotsHTML) {
        slotsEl.innerHTML = slotsHTML;
        slotsEl._html = slotsHTML;
      }
      const burnEl = el.querySelector('.burn');
      burnEl.hidden = !o.burn;
      if (o.burn) burnEl.textContent = 'BURNING - ' + playerName(o.burnBy) + ' must fix it!';
      if (o.burn && !el._burn) {
        el.animate(
          [{ transform: 'translateX(0)' }, { transform: 'translateX(-6px)' }, { transform: 'translateX(6px)' }, { transform: 'translateX(0)' }],
          { duration: 300 }
        );
      }
      el._burn = o.burn;
    }
    for (const [id, el] of orderEls) {
      if (seen.has(id)) continue;
      orderEls.delete(id);
      const delivered = fresh.some(l => l.includes('delivered'));
      banner(
        (delivered ? '✔ ' : '✖ ') + el._name + ' - ' + quip(delivered ? DELIVERED_QUIPS : FAILED_QUIPS),
        delivered ? 'delivered' : 'failed'
      );
      el.animate([{ opacity: 1 }, { opacity: 0, transform: 'scale(.86)' }], { duration: 380, fill: 'forwards' })
        .onfinish = () => el.remove();
    }
    if (!view.orders.length) {
      ordersEl.innerHTML = '<p class="muted" style="padding:0 16px">No orders on the table right now…</p>';
    }

    $('feed').innerHTML = view.feed.map(line => `<li>${esc(line)}</li>`).join('');

    const inter = $('intermission');
    if (view.phase === 'intermission') {
      if (!intermissionShown) {
        intermissionShown = true;
        inter.hidden = false;
        inter.innerHTML =
          `<div class="winsub" style="font-size:1rem">SERVICE ${view.service} COMPLETE</div>` +
          `<div class="winname" style="font-size:2rem">✔ ${view.delivered} delivered · ✖ ${view.failed} failed</div>` +
          `<div class="winsub" id="interCount"></div>`;
      }
      const c = $('interCount');
      if (c) c.textContent = 'Next service in ' + Math.ceil(view.intermissionLeft || 0) + 's';
    } else if (intermissionShown) {
      intermissionShown = false;
      inter.hidden = true;
      inter.innerHTML = '';
    }

    const winner = $('winner');
    if (view.phase === 'over' && view.winner >= 0) {      if (!winnerShown) {
        winnerShown = true;
        winner.hidden = false;
        winner.innerHTML =
          `<div class="confetti">${confetti()}</div>` +
          `<div class="trophy">👑</div>` +
          `<div class="winname">${esc(playerName(view.winner))} wins!</div>` +
          `<div class="winsub">${(view.players.find(p => p.id === view.winner) || {}).coins ?? 0} coins · ${view.service} services</div>` +
          `<div class="winner-actions">` +
          `<a class="btn" href="/">Main menu</a>` +
          `<button id="againBtn" class="primary">Play again</button>` +
          `</div>`;
        $('againBtn').onclick = async () => {
          const res = await fetch('/api/rooms', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ seats: view.maxSeats, mode: view.mode }),
          });
          const data = await res.json();
          if (res.ok) location.href = `/table/${data.code}?host=${data.hostToken}`;
        };
      }
    } else if (winnerShown) {
      winnerShown = false;
      winner.hidden = true;
      winner.innerHTML = '';
    }
  }
})();
