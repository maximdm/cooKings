(() => {
  const code = location.pathname.split('/').filter(Boolean).pop().toUpperCase();
  const key = 'cookings-token-' + code;
  const ART = window.CK_ART || {};
  let token = localStorage.getItem(key);
  let view = null;
  let selected = -1;
  let firstOrder = null;
  let tab = 'table';
  let lastTurn = -1;
  let prevCoins = null;
  let prevMisses = null;
  let prevOut = false;
  let stampUntil = 0;
  const orderEls = new Map();
  let handSig = '';
  let prevHandLen = 0;
  let voteSig = '';
  let lastService = 0;
  let lastPhase = '';
  let lastFeedLine = '';
  let tutStep = -1;
  const TUT_KEY = 'cookings-tutorial-done';

  const $ = id => document.getElementById(id);
  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const PLAYER_TARGETS = ['swap_turn', 'change_hands', 'minus_one_card', 'plus_one_card'];
  const EFFECT_LABEL = {
    freeze: 'Freeze an order',
    swap_turn: 'Swap turn',
    change_hands: 'Swap hands',
    minus_one_card: 'Steal a card',
    plus_one_card: 'Give a card',
    rotate_hourglass: 'Swap timers',
    destroy_equipment: 'Destroy equipment',
    throw_ingredient: 'Throw ingredient',
    burn_kitchen: 'Burn the kitchen',
  };
  const KIND_BAND = { ingredient: 'INGREDIENT', equipment: 'EQUIPMENT', special: 'SPECIAL' };

  function toast(msg) {
    const t = $('toast');
    t.textContent = msg;
    t.hidden = false;
    clearTimeout(t._h);
    t._h = setTimeout(() => (t.hidden = true), 2500);
  }

  async function api(path, body) {
    const res = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || 'HTTP ' + res.status);
    return data;
  }

  function connect() {
    const es = new EventSource(`/api/rooms/${code}/events?token=${encodeURIComponent(token)}`);
    es.onmessage = ev => {
      view = JSON.parse(ev.data);
      render();
    };
    let probing = false;
    es.onerror = async () => {
      if (probing) return;
      probing = true;
      let status;
      try {
        const res = await fetch(`/api/rooms/${code}/status?token=${encodeURIComponent(token)}`);
        status = res.ok ? await res.json() : null;
      } catch (_) {
        status = undefined;
      }
      probing = false;
      if (status === undefined) return;
      if (status !== null && status.validSeat) return;
      es.close();
      localStorage.removeItem(key);
      token = null;
      view = null;
      $('game').hidden = true;
      $('tabs').hidden = true;
      $('joinBox').hidden = false;
      $('joinTitle').textContent = status === null ? t('roomNotFound') : t('roomLost');
      $('joinBtn').hidden = false;
      $('nameInput').hidden = false;
      $('startBtn').hidden = true;
    };
  }

  async function join() {
    const name = $('nameInput').value.trim() || 'Chef';
    const data = await api(`/api/rooms/${code}/join`, { name });
    token = data.token;
    localStorage.setItem(key, token);
    connect();
  }

  $('joinBtn').onclick = () => join().catch(e => toast(e.message));
  $('startBtn').onclick = () =>
    api(`/api/rooms/${code}/start`, { token }).catch(e => toast(e.message));
  $('nameInput').addEventListener('keydown', e => {
    if (e.key === 'Enter') $('joinBtn').click();
  });
  $('tutNext').onclick = () => {
    tutStep++;
    renderTutorial();
  };
  $('tutSkip').onclick = () => closeTutorial();

  function openTutorial() {
    if (localStorage.getItem(TUT_KEY) || tutStep >= 0) return;
    tutStep = 0;
    renderTutorial();
  }

  function renderTutorial() {
    const steps = [
      { title: t('tutCardsTitle'), text: t('tutCardsText') },
      { title: t('tutTableTitle'), text: t('tutTableText') },
      { title: t('tutEquipTitle'), text: t('tutEquipText') },
      { title: t('tutSabTitle'), text: t('tutSabText') },
    ];
    if (tutStep < 0 || tutStep >= steps.length) {
      closeTutorial();
      return;
    }
    $('tutorial').hidden = false;
    $('tutTitle').textContent = steps[tutStep].title;
    $('tutText').textContent = steps[tutStep].text;
    $('tutNext').textContent = tutStep === steps.length - 1 ? t('gotIt') : t('next');
    $('tutSkip').textContent = t('skip');
    $('tutDots').textContent = steps.map((_, i) => (i === tutStep ? '●' : '○')).join(' ');
  }

  function closeTutorial() {
    tutStep = -1;
    $('tutorial').hidden = true;
    localStorage.setItem(TUT_KEY, '1');
  }

  // --- small synthesized sound effects ---
  let soundOn = true;
  let actx = null;
  function audioCtx() {
    if (!actx) {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (AC) actx = new AC();
    }
    if (actx && actx.state === 'suspended') actx.resume();
    return actx;
  }
  document.addEventListener('pointerdown', () => audioCtx(), { once: true });
  $('snd').onclick = () => {
    soundOn = !soundOn;
    $('snd').textContent = soundOn ? '🔊' : '🔇';
  };
  function tone(freq, dur, type = 'sine', gain = 0.06, delay = 0) {
    if (!soundOn) return;
    const c = audioCtx();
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
  const SFX = {
    turn: () => { tone(660, .12); tone(880, .16, 'sine', .06, .1); },
    coin: () => { tone(1046, .09, 'square', .04); tone(1318, .12, 'square', .04, .08); },
    play: () => { tone(320, .06, 'triangle', .05); },
    vote: () => { tone(440, .12, 'triangle', .06); tone(440, .12, 'triangle', .06, .18); },
  };

  document.querySelectorAll('#tabs button').forEach(b => {
    b.onclick = () => setTab(b.dataset.tab);
  });

  function setTab(name) {
    tab = name;
    document.querySelectorAll('#tabs button').forEach(b => {
      b.classList.toggle('active', b.dataset.tab === name);
    });
    for (const panel of ['cards', 'table', 'log']) {
      $('tab-' + panel).hidden = panel !== name;
    }
  }

  const playerName = id => {
    const p = view && view.players.find(p => p.id === id);
    return p ? p.name : '?';
  };

  const cardName = c => {
    if (c.kind === 'ingredient') return c.name;
    if (c.kind === 'equipment') return c.tool.replace(/_/g, ' ');
    return EFFECT_LABEL[c.effect] || c.effect;
  };

  const cardArt = c => {
    if (c.kind === 'ingredient') return (ART.ingredient || {})[c.category];
    if (c.kind === 'equipment') return (ART.equipment || {})[c.tool];
    if (c.kind === 'special') return (ART.special || {})[c.effect];
    return null;
  };

  const catLabel = cat => cat.replace(/_/g, ' ');

  function slots(o) {
    const parts = [];
    for (const [cat, n] of Object.entries(o.need)) {
      const have = Math.min(o.placed[cat] || 0, n);
      const src = (ART.ingredient || {})[cat];
      parts.push(`<span class="slot ${have >= n ? 'done' : ''}">${src ? `<img src="${src}" alt="">` : ''}${catLabel(cat)} ${have}/${n}</span>`);
    }
    for (const [cat, n] of Object.entries(o.placed)) {
      if (cat in o.need) continue;
      const src = (ART.ingredient || {})[cat];
      parts.push(`<span class="slot wrong">${src ? `<img src="${src}" alt="">` : ''}${catLabel(cat)} x${n}</span>`);
    }
    const eqSrc = (ART.equipment || {})[o.equip || o.equipment];
    const eqAlt = !o.equip && o.equipmentAlt ? ' / ' + catLabel(o.equipmentAlt) : '';
    parts.push(`<span class="slot equip ${o.equip ? 'done' : ''}">${eqSrc ? `<img src="${eqSrc}" alt="">` : ''}${catLabel(o.equip || o.equipment)}${eqAlt}${o.equip ? '' : ' ?'}</span>`);
    return parts.join('');
  }

  function render() {
    if (!view) return;
    $('code').textContent = view.code;

    if (!view.started) {
      $('game').hidden = true;
      $('tabs').hidden = true;
      $('turnBar').textContent = t('lobby');
      $('turnBar').className = 'turnstrip';
      $('deckline').textContent = '';
      $('hint').textContent = '';
      $('joinBox').hidden = false;
      $('joinTitle').textContent = token ? t('waitingHost') : t('joinKitchen');
      $('joinBtn').hidden = !!token;
      $('nameInput').hidden = !!token;
      $('startBtn').hidden = !view.canStart;
      $('chef').hidden = true;
      return;
    }
    $('joinBox').hidden = true;
    $('game').hidden = false;
    $('tabs').hidden = false;
    setTab(tab);

    const me = view.me;
    const serviceChanged = view.service !== lastService;
    $('coins').textContent = t('coins', { n: me ? me.coins : 0 });
    if (me) {
      const coinsEl = $('coins');
      if (prevCoins !== null && me.coins !== prevCoins) {
        coinsEl.classList.remove('bump');
        void coinsEl.offsetWidth;
        coinsEl.classList.add('bump');
        SFX.coin();
        const r = coinsEl.getBoundingClientRect();
        floatDelta(r.left - 34, r.top + 4, (me.coins > prevCoins ? '+' : '') + (me.coins - prevCoins), me.coins < prevCoins);
      }
      prevCoins = me.coins;
      if (prevMisses !== null && me.misses > prevMisses && !me.out) stampTurn(t('skipped'));
      if (me.out && !prevOut) stampTurn(t('outForService'));
      prevMisses = me.misses;
      prevOut = me.out;

      const chef = $('chef');
      chef.hidden = false;
      const src = me.role === 'saboteur' ? (ART.chef || {}).saboteur : (ART.chef || {}).king;
      chef.innerHTML = (src ? `<img src="${src}" alt="">` : '') + (me.role === 'saboteur' ? "Cu'cu'cu" : 'King');
      chef.className = 'chef ' + (me.role === 'saboteur' ? 'sab' : 'king');
    } else {
      $('chef').hidden = true;
    }

    const tb = $('turnBar');
    if (Date.now() >= stampUntil) {
      tb.classList.remove('mine');
      tb.classList.remove('stamp');
      if (view.phase === 'over') {
        tb.textContent = view.winner >= 0 ? t('gameOverWin', { name: playerName(view.winner) }) : t('gameOver');
      } else if (view.phase === 'intermission') {
        tb.textContent = t('serviceComplete', { n: view.service, n2: Math.ceil(view.intermissionLeft || 0) });
      } else if (view.phase === 'vote') {
        tb.textContent = t('votingTime');
      } else if (view.current === view.you) {
        tb.textContent = t('yourTurn', { n: Math.ceil(view.turnLeft) });
        tb.classList.add('mine');
      } else {
        tb.textContent = t('otherTurn', { name: playerName(view.current), n: Math.ceil(view.turnLeft) });
      }
    }

    $('deckline').innerHTML =
      `<img src="/static/cardback.svg" alt=""> ${view.deckCount ?? 0} ${t('deckDraw')} · ` +
      `${view.discardCount ?? 0} ${t('deckDiscard')}${view.discardTop ? ' (' + t('deckTop') + ': ' + esc(view.discardTop) + ')' : ''}`;

    const windowSecs = view.turnWindow || 15;
    const prog = view.phase === 'playing' ? Math.max(0, Math.min(1, view.turnLeft / windowSecs)) : 0;
    $('turnProgress').style.width = prog * 100 + '%';
    $('turnProgress').classList.toggle('mine', view.current === view.you);

    const sel = me && selected >= 0 ? me.hand[selected] : null;
    const myTurn = view.phase === 'playing' && view.current === view.you;

    const ordersEl = $('orders');
    const seen = new Set();
    for (const o of view.orders) {
      seen.add(o.id);
      let el = orderEls.get(o.id);
      if (!el) {
        el = document.createElement('button');
        el.type = 'button';
        el.innerHTML = `
          <div class="orderhead">
            <b></b>
            <div class="glassbox" aria-hidden="true">
              <img class="glass" src="/art/hourglass/hourglass_1.svg" alt="">
              <span class="clock"></span>
            </div>
          </div>
          <div class="bar"><div></div></div>
          <div class="slots"></div>
          <div class="burn" hidden></div>`;
        el.onclick = () => onOrder(o.id);
        ordersEl.appendChild(el);
        orderEls.set(o.id, el);
        el.animate(
          [{ transform: 'translateY(16px) scale(.95)', opacity: 0 }, { transform: 'none', opacity: 1 }],
          { duration: 300, easing: 'ease-out' }
        );
      }
      let targetable = false;
      if (sel && myTurn) {
        if (sel.kind === 'ingredient') targetable = !o.burn && !o.equip;
        else if (sel.kind === 'equipment') targetable = o.complete && !o.equip && !o.burn;
        else if (sel.kind === 'special') targetable = true;
      }
      const time = Math.max(0, o.timeLeft);
      el.className =
        'order' +
        (o.burn ? ' burning' : '') +
        (o.frozen ? ' frozen' : '') +
        (time < 10 ? ' urgent' : '') +
        (sel ? (targetable ? ' can-target' : ' dim') : '');
      el.querySelector('.orderhead b').textContent = o.name;
      const clock = el.querySelector('.clock');
      clock.textContent = Math.ceil(time);
      clock.classList.toggle('hot', time < 10);
      el.querySelector('.bar div').style.width = Math.min(100, (time / 90) * 100) + '%';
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
      el.animate([{ opacity: 1 }, { opacity: 0, transform: 'scale(.9)' }], { duration: 300, fill: 'forwards' })
        .onfinish = () => el.remove();
    }
    if (!view.orders.length) {
      ordersEl.innerHTML = '<p class="muted pad">' + t('noOrders') + '</p>';
    }

    const plEl = $('players');
    plEl.innerHTML = '';
    const canTargetPlayer = sel && myTurn && PLAYER_TARGETS.includes(sel.effect);
    for (const p of view.players) {
      const chip = document.createElement('button');
      const targetable = canTargetPlayer && p.id !== view.you;
      chip.className =
        'pchip' +
        (p.id === view.current ? ' turn' : '') +
        (p.out ? ' out' : '') +
        (p.id === view.you ? ' me' : '') +
        (targetable ? ' can-target' : '');
      chip.innerHTML = `${p.id === view.you ? '' : '<img class="chipcard" src="/static/cardback.svg" alt="">'}${esc(p.name)}${p.id === view.you ? ' (you)' : ''}${p.bot ? ' (bot)' : ''} <b>${p.coins ?? 0}</b> <span class="muted">· 🂠 ${p.hand ?? 0}</span>`;
      chip.onclick = () => onPlayer(p.id);
      plEl.appendChild(chip);
    }

    const handEl = $('hand');
    const hand = me ? me.hand : [];
    const handSignature = JSON.stringify(hand) + '|' + selected + '|' + view.service;
    if (handSignature !== handSig) {
      handSig = handSignature;
      handEl.innerHTML = '';
      hand.forEach((c, i) => {
        const b = document.createElement('button');
        b.className = 'cardface ' + c.kind + (selected === i ? ' selected' : '');
        const art = cardArt(c);
        b.innerHTML = `
          <span class="band">${KIND_BAND[c.kind] || ''}</span>
          <span class="art"><span class="artcircle">${art ? `<img src="${art}" alt="">` : '<span class="fallback">🍝</span>'}</span></span>
          <span class="label">${cardName(c)}</span>`;
        b.onclick = () => {
          selected = selected === i ? -1 : i;
          firstOrder = null;
          if (selected >= 0) setTab('table');
          render();
        };
        handEl.appendChild(b);
      });
      if (!handEl.children.length) {
        handEl.innerHTML = '<p class="muted small">' + t('noCards') + '</p>';
      } else if (serviceChanged || hand.length > prevHandLen) {
        Array.from(handEl.children).forEach((el, i) => {
          el.animate(
            [{ transform: 'translateY(26px) rotate(-4deg) scale(.8)', opacity: 0 }, { transform: 'none', opacity: 1 }],
            { duration: 320, delay: i * 60, easing: 'ease-out', fill: 'backwards' }
          );
        });
      }
      prevHandLen = hand.length;
    }

    $('chefInfo').innerHTML = me
      ? `<div class="chefcard ${me.role === 'saboteur' ? 'sab' : 'king'}">
           <img src="${me.role === 'saboteur' ? (ART.chef || {}).saboteur : (ART.chef || {}).king}" alt="">
           <div>
             <b>${me.role === 'saboteur' ? t('youSaboteur') : t('youKing')}</b>
             <p class="muted small">${me.role === 'saboteur' ? t('sabHint') : t('kingHint')}</p>
           </div>
         </div>`
      : '';

    const burnBtn = $('burnBtn');
    burnBtn.hidden = !(sel && myTurn && sel.effect === 'burn_kitchen');
    burnBtn.onclick = () => send({ type: 'special', card: selected });

    let hint;
    if (view.phase === 'over') hint = t('hintOver');
    else if (!me) hint = t('hintSpectating');
    else if (selected < 0) hint = myTurn ? t('hintPick') : t('hintWaiting', { name: playerName(view.current) });
    else if (!myTurn) hint = t('hintNotTurn');
    else if (sel.kind === 'ingredient') hint = t('hintAdd', { name: sel.name });
    else if (sel.kind === 'equipment') hint = t('hintPlate');
    else if (PLAYER_TARGETS.includes(sel.effect)) hint = t('hintChef');
    else if (sel.effect === 'rotate_hourglass') hint = firstOrder ? t('hintSecondOrder') : t('hintFirstOrder');
    else if (sel.effect === 'burn_kitchen') hint = t('hintBurn');
    else hint = t('hintTarget');
    $('hint').textContent = hint;

    const vb = $('voteBox');
    if (me && (view.phase === 'vote' || view.phase === 'over')) {
      vb.hidden = false;
      const voteSignature = JSON.stringify([view.phase, view.voted, me.role, view.winner, me.coins, view.players.map(p => p.name)]);
      if (voteSignature !== voteSig) {
        voteSig = voteSignature;
        const targets = $('voteTargets');
        targets.innerHTML = '';
        if (view.phase === 'over') {
          $('voteTitle').textContent = view.winner >= 0 ? t('wins', { name: playerName(view.winner) }) : t('gameOver');
          $('voteSub').textContent = t('finishedCoins', { n: me.coins });
          const b = document.createElement('button');
          b.className = 'primary votebtn';
          b.textContent = t('mainMenu');
          b.onclick = () => (location.href = '/');
          targets.appendChild(b);
        } else if (me.role === 'saboteur') {
          $('voteTitle').textContent = t('voteSabTitle');
          $('voteSub').textContent = t('voteSabSub');
        } else if (view.voted) {
          $('voteTitle').textContent = t('voteCastTitle');
          $('voteSub').textContent = t('voteCastSub');
        } else {
          $('voteTitle').textContent = t('voteTitle');
          $('voteSub').textContent = t('voteSub');
          for (const p of view.players) {
            if (p.id === me.id) continue;
            const b = document.createElement('button');
            b.className = 'votebtn';
            b.textContent = p.name;
            b.onclick = () => api(`/api/rooms/${code}/vote`, { token, target: p.id }).catch(e => toast(e.message));
            targets.appendChild(b);
            b.animate(
              [{ transform: 'scale(.7)', opacity: 0 }, { transform: 'scale(1)', opacity: 1 }],
              { duration: 250, easing: 'ease-out' }
            );
          }
        }
      }
    } else {
      vb.hidden = true;
      voteSig = '';
    }

    $('feed').innerHTML = view.feed.map(line => `<li>${esc(line)}</li>`).join('');

    if (myTurn && lastTurn !== view.you && navigator.vibrate) navigator.vibrate(150);
    if (myTurn && lastTurn !== view.you) SFX.turn();
    lastTurn = view.current;

    openTutorial();

    if (serviceChanged) {
      splash('SERVICE ' + view.service);
      lastService = view.service;
    }
    if (view.phase !== lastPhase) {
      if (view.phase === 'vote') { splash('VOTE!'); SFX.vote(); }
      lastPhase = view.phase;
    }
    const lastLine = view.feed[view.feed.length - 1] || '';
    if (lastLine !== lastFeedLine) {
      if (lastLine.startsWith('Vote result')) {
        const caught = lastLine.includes('caught true');
        splash(caught ? 'CAUGHT!' : 'GOT AWAY!', caught ? 'good' : 'bad');
      }
      lastFeedLine = lastLine;
    }
  }

  function onOrder(orderId) {
    if (!view || !view.me || selected < 0) return;
    const card = view.me.hand[selected];
    if (!card) return;
    if (!(view.phase === 'playing' && view.current === view.you)) return toast(t('toastNotTurn'));
    if (card.kind === 'ingredient' || card.kind === 'equipment') {
      send({ type: card.kind, card: selected, order: orderId });
    } else if (card.kind === 'special') {
      if (['freeze', 'destroy_equipment', 'throw_ingredient'].includes(card.effect)) {
        send({ type: 'special', card: selected, order: orderId });
      } else if (card.effect === 'rotate_hourglass') {
        if (firstOrder === null) {
          firstOrder = orderId;
          toast(t('toastSecondOrder'));
          render();
        } else if (firstOrder !== orderId) {
          send({ type: 'special', card: selected, order: firstOrder, targetOrder: orderId });
        }
      } else if (card.effect === 'burn_kitchen') {
        send({ type: 'special', card: selected });
      } else {
        toast(t('toastChefTarget'));
      }
    }
  }

  function onPlayer(id) {
    if (!view || !view.me || selected < 0 || id === view.you) return;
    const card = view.me.hand[selected];
    if (!card || card.kind !== 'special' || !PLAYER_TARGETS.includes(card.effect)) return;
    if (!(view.phase === 'playing' && view.current === view.you)) return toast(t('toastNotTurn'));
    send({ type: 'special', card: selected, targetPlayer: id });
  }

  async function send(body) {
    try {
      if (body.card !== undefined) ghostCard(body.card);
      SFX.play();
      await api(`/api/rooms/${code}/action`, Object.assign({ token }, body));
      selected = -1;
      firstOrder = null;
    } catch (e) {
      toast(e.message);
    }
  }

  function splash(text, cls) {
    const s = document.createElement('div');
    s.className = 'fx-splash ' + (cls || '');
    s.textContent = text;
    $('fx').appendChild(s);
    setTimeout(() => s.remove(), 1600);
  }

  function floatDelta(x, y, text, down) {    const s = document.createElement('span');
    s.className = 'fx-delta' + (down ? ' down' : '');
    s.textContent = text;
    s.style.left = x + 'px';
    s.style.top = y + 'px';
    $('fx').appendChild(s);
    setTimeout(() => s.remove(), 950);
  }

  function stampTurn(text) {
    stampUntil = Date.now() + 1100;
    const tb = $('turnBar');
    tb.classList.remove('mine');
    tb.classList.add('stamp');
    tb.textContent = text;
    setTimeout(() => {
      tb.classList.remove('stamp');
      stampUntil = 0;
      if (view) render();
    }, 1100);
  }

  function ghostCard(index) {
    const el = document.querySelectorAll('#hand .cardface')[index];
    if (!el) return;
    const r = el.getBoundingClientRect();
    const g = el.cloneNode(true);
    g.classList.add('ghost');
    g.style.left = r.left + 'px';
    g.style.top = r.top + 'px';
    g.style.width = r.width + 'px';
    document.body.appendChild(g);
    requestAnimationFrame(() => requestAnimationFrame(() => g.classList.add('fly')));
    setTimeout(() => g.remove(), 650);
  }

  document.title = code + ' - cooKINGS';
  applyI18n();
  if (token) {
    $('turnBar').textContent = t('connecting');
    connect();
  } else {
    $('joinBox').hidden = false;
  }
})();
