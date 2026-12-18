// Lógica do painel de snippets (sem DOM). Script clássico: expõe GlzSnippets.
var GlzSnippets = (function () {
  'use strict';

  function norm(s) {
    return String(s || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
  }

  // todas as palavras de q aparecem em nome, comando ou tags
  function match(s, q) {
    var words = norm(q).split(/\s+/).filter(Boolean);
    var hay = norm([s.name, s.cmd].concat(s.tags || []).join(' '));
    return words.every(function (w) { return hay.indexOf(w) >= 0; });
  }

  function sortSnippets(list) {
    return list.slice().sort(function (a, b) { return norm(a.name).localeCompare(norm(b.name)); });
  }

  var n = 0;
  function newID() {
    n++;
    return Date.now().toString(36) + '-' + n.toString(36) + '-' + Math.random().toString(36).slice(2, 8);
  }

  function parseTags(s) {
    var out = [];
    String(s || '').split(/[\s,]+/).forEach(function (t) { if (t && out.indexOf(t) < 0) out.push(t); });
    return out;
  }

  // snippets a partir das chaves do storage (s:<id> → {name, cmd, tags})
  function fromStore(keys, get) {
    var out = [];
    keys.forEach(function (k) {
      if (k.slice(0, 2) !== 's:') return;
      var v = get(k);
      if (!v || typeof v.name !== 'string' || typeof v.cmd !== 'string') return;
      out.push({ id: k.slice(2), name: v.name, cmd: v.cmd, tags: Array.isArray(v.tags) ? v.tags.map(String) : [] });
    });
    return out;
  }

  return { match: match, sortSnippets: sortSnippets, newID: newID, parseTags: parseTags, fromStore: fromStore };
})();
