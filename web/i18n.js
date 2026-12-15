// UI strings. Add a locale by copying the "en" map and translating it -
// window.LANG picks the browser language when a locale exists.
window.I18N = {
  en: {
    // tabs
    tabCards: 'Your cards',
    tabTable: 'Table',
    tabLog: 'Log',
    // join / lobby
    joinKitchen: 'Join the kitchen',
    waitingHost: 'Waiting for the host to start…',
    namePlaceholder: 'Your chef name',
    join: 'Join',
    startService: 'START THE SERVICE',
    lobby: 'Lobby - waiting for the host',
    connecting: 'Connecting…',
    coins: '{n} coins',
    // chef info
    youSaboteur: "You are Cu'cu'cu",
    youKing: 'You are a King chef',
    sabHint: 'Secretly make dishes fail and keep a straight face.',
    kingHint: 'Cook as many dishes as you can - the saboteur is among you.',
    // turn strip
    yourTurn: 'YOUR TURN - {n}s',
    otherTurn: "{name}'s turn - {n}s",
    votingTime: 'Voting time - who is the saboteur?',
    gameOverWin: 'Game over - {name} wins!',
    gameOver: 'Game over',
    serviceComplete: 'Service {n} complete - next in {n2}s',
    skipped: 'SKIPPED!',
    outForService: 'OUT FOR THIS SERVICE',
    // deck line
    deckDraw: 'draw',
    deckDiscard: 'discard',
    deckTop: 'top',
    // hints
    hintOver: 'Game over - thanks for playing!',
    hintSpectating: 'Spectating',
    hintPick: 'Your turn: pick a card',
    hintWaiting: 'Waiting for {name}',
    hintNotTurn: 'Not your turn yet',
    hintAdd: 'Tap an order to add {name}',
    hintPlate: 'Tap a ready order to plate it',
    hintChef: 'Tap a chef to target them',
    hintFirstOrder: 'Tap the first order',
    hintSecondOrder: 'Tap the second order',
    hintBurn: 'Press the red button to burn it all',
    hintTarget: 'Tap an order to target it',
    // lists
    chefs: 'Chefs',
    noCards: 'No cards - you draw one on your next turn.',
    noOrders: 'No orders on the table right now…',
    burnKitchen: 'BURN THE KITCHEN',
    // vote / takeover
    voteTitle: 'Who is the saboteur?',
    voteSub: 'Point at one chef',
    voteSabTitle: 'Vote time',
    voteSabSub: 'Saboteurs do not vote - keep a straight face',
    voteCastTitle: 'Vote cast',
    voteCastSub: 'Waiting for the others…',
    wins: '{name} wins!',
    finishedCoins: 'You finished with {n} coins',
    mainMenu: 'Main menu',
    nextIn: 'Next service in {n}s',
    // toasts
    toastNotTurn: 'Not your turn yet',
    toastSecondOrder: 'Now tap the second order',
    toastChefTarget: 'This card targets a chef - tap one in the Chefs list',
    roomNotFound: 'Room not found - check the code',
    roomLost: 'Room lost (server restarted?) - join again',
    // tutorial
    tutCardsTitle: 'Your cards',
    tutCardsText: 'This is your hand. Tap a card to pick it - the cards in your hand are only visible to you.',
    tutTableTitle: 'The table',
    tutTableText: 'After picking a card, tap an order to play it. The order shows what the dish still needs and how much time is left.',
    tutEquipTitle: 'The equipment',
    tutEquipText: 'The equipment must be the last card on a dish. Match one of the order tools and you earn the tip - 1 coin.',
    tutSabTitle: 'The saboteur',
    tutSabText: 'One chef secretly wants dishes to fail. At the end of the service everyone votes for who they think it was.',
    next: 'Next',
    gotIt: 'Got it',
    skip: 'Skip',
  },
};

window.LANG = (() => {
  const supported = Object.keys(window.I18N);
  const want = (navigator.language || 'en').slice(0, 2).toLowerCase();
  return supported.includes(want) ? want : 'en';
})();

window.t = (key, vars) => {
  let s = (window.I18N[window.LANG] || window.I18N.en)[key] ?? key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) s = s.split('{' + k + '}').join(v);
  }
  return s;
};

window.applyI18n = () => {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.textContent = t(el.dataset.i18n);
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    el.placeholder = t(el.dataset.i18nPlaceholder);
  });
};
