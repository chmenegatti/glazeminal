// lorem.js: texto de enchimento. rnd é injetável (testes); o padrão é
// Math.random, que aqui não precisa ser imprevisível.
var GlzLorem = (function () {
  'use strict';

  var CLASSIC = 'Lorem ipsum dolor sit amet, consectetur adipiscing elit.';
  var WORDS = ('lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore ' +
    'magna aliqua enim ad minim veniam quis nostrud exercitation ullamco laboris nisi aliquip ex ea commodo consequat duis ' +
    'aute irure in reprehenderit voluptate velit esse cillum fugiat nulla pariatur excepteur sint occaecat cupidatat non ' +
    'proident sunt culpa qui officia deserunt mollit anim id est laborum').split(' ');

  function make(kind, count, classic, rnd) {
    rnd = rnd || Math.random;
    count = Math.max(1, Math.min(1000, Math.floor(count) || 1));
    function pick(a, b) { return a + Math.floor(rnd() * (b - a + 1)); }
    function word() { return WORDS[Math.floor(rnd() * WORDS.length)]; }
    function sentence() {
      var n = pick(6, 14), w = [];
      for (var i = 0; i < n; i++) w.push(word());
      if (n > 9) w[pick(3, n - 4)] += ',';
      var s = w.join(' ');
      return s[0].toUpperCase() + s.slice(1) + '.';
    }
    var i, out = [];
    if (kind === 'w') {
      if (classic) out = CLASSIC.toLowerCase().replace(/[,.]/g, '').split(' ').slice(0, count);
      while (out.length < count) out.push(word());
      return out.join(' ');
    }
    if (kind === 's') {
      for (i = 0; i < count; i++) out.push(i === 0 && classic ? CLASSIC : sentence());
      return out.join(' ');
    }
    for (i = 0; i < count; i++) {
      var p = [], n = pick(4, 7);
      for (var j = 0; j < n; j++) p.push(i === 0 && j === 0 && classic ? CLASSIC : sentence());
      out.push(p.join(' '));
    }
    return out.join('\n\n');
  }

  return { make: make };
})();
