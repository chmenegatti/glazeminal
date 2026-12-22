// semver.js: versões semânticas 2.0 e faixas como as do npm
var GlzSemver = (function () {
  'use strict';
  var ID = '(?:0|[1-9]\\d*|\\d*[a-zA-Z-][0-9a-zA-Z-]*)';
  var FULL = new RegExp('^(0|[1-9]\\d*)\\.(0|[1-9]\\d*)\\.(0|[1-9]\\d*)(?:-(' + ID + '(?:\\.' + ID + ')*))?(?:\\+([0-9a-zA-Z-]+(?:\\.[0-9a-zA-Z-]+)*))?$');
  var NUM = '(0|[1-9]\\d*|[xX*])';
  var PART = new RegExp('^' + NUM + '(?:\\.' + NUM + ')?(?:\\.' + NUM + ')?(?:-(' + ID + '(?:\\.' + ID + ')*))?(?:\\+[0-9a-zA-Z.-]+)?$');

  // {M, m, p, pre: [...], build} ou null; aceita v ou = na frente
  function parse(v) {
    var x = FULL.exec(String(v).trim().replace(/^[v=]\s*/i, ''));
    if (!x) return null;
    return { M: +x[1], m: +x[2], p: +x[3], pre: x[4] ? x[4].split('.') : [], build: x[5] || '' };
  }
  function valid(v) { return parse(v) !== null; }
  function str(v) { return v.M + '.' + v.m + '.' + v.p + (v.pre.length ? '-' + v.pre.join('.') : ''); }

  function cmpId(a, b) {
    var na = /^\d+$/.test(a), nb = /^\d+$/.test(b);
    if (na && nb) return Math.sign(+a - +b);
    if (na !== nb) return na ? -1 : 1;
    return a < b ? -1 : a > b ? 1 : 0;
  }
  function cmp(a, b) {
    var d = Math.sign(a.M - b.M) || Math.sign(a.m - b.m) || Math.sign(a.p - b.p);
    if (d) return d;
    if (!a.pre.length || !b.pre.length) return a.pre.length ? -1 : b.pre.length ? 1 : 0;
    for (var i = 0; i < Math.max(a.pre.length, b.pre.length); i++) {
      if (i >= a.pre.length) return -1;
      if (i >= b.pre.length) return 1;
      var c = cmpId(a.pre[i], b.pre[i]);
      if (c) return c;
    }
    return 0;
  }
  function compare(a, b) {
    var x = typeof a === 'string' ? parse(a) : a, y = typeof b === 'string' ? parse(b) : b;
    return x && y ? cmp(x, y) : NaN;
  }

  // ---- faixas ----
  function ver(M, m, p, pre) { return { M: M, m: m, p: p, pre: pre || [] }; }
  // limite que o próprio código cria (X.Y.Z-0): não libera pré-lançamento
  function syn(M, m, p) { var v = ver(M, m, p, ['0']); v.synth = true; return v; }
  function c(op, v) { return { op: op, v: v }; }
  // versão parcial do PART; null se vier número depois de coringa (x.1.2)
  function partial(s) {
    var x = PART.exec(s), wild = false;
    if (!x) return null;
    for (var i = 1; i <= 3 && x[i] !== undefined; i++) {
      if (/^[xX*]$/.test(x[i])) wild = true;
      else if (wild) return null;
    }
    return x;
  }
  function num(s) { return s === undefined || /^[xX*]$/.test(s) ? null : +s; }

  // um pedaço de faixa (operador + versão parcial) vira comparadores;
  // [] é "qualquer"; null é inválido
  function piece(op, s) {
    var x = partial(s);
    if (!x) return null;
    var M = num(x[1]), m = M === null ? null : num(x[2]), p = m === null ? null : num(x[3]), pre = x[4] ? x[4].split('.') : [];
    var low = ver(M || 0, m || 0, p || 0, pre);
    if (M === null) return op === '<' || op === '>' ? [c('<', syn(0, 0, 0))] : [];
    var up = m === null ? syn(M + 1, 0, 0) : syn(M, m + 1, 0);
    switch (op) {
      case '': case '=': return p !== null ? [c('=', low)] : [c('>=', low), c('<', up)];
      case '~': return [c('>=', low), c('<', up)];
      case '^':
        if (M > 0 || m === null) return [c('>=', low), c('<', syn(M + 1, 0, 0))];
        if (m > 0 || p === null) return [c('>=', low), c('<', syn(0, m + 1, 0))];
        return [c('>=', low), c('<', syn(0, 0, p + 1))];
      case '>': return p !== null ? [c('>', low)] : [c('>=', ver(up.M, up.m, 0))];
      case '>=': return [c('>=', low)];
      case '<': return [c('<', p !== null ? low : syn(low.M, low.m, low.p))];
      case '<=': return p !== null ? [c('<=', low)] : [c('<', up)];
    }
    return null;
  }

  function range(r) {
    var sets = [];
    var ok = String(r).split('||').every(function (part) {
      part = part.trim();
      var set = [], h = /^(\S+)\s+-\s+(\S+)$/.exec(part);
      if (h) {
        var lo = piece('>=', h[1]), x = partial(h[2]);
        if (!lo || !x) return false;
        var M = num(x[1]), m = M === null ? null : num(x[2]), p = m === null ? null : num(x[3]);
        set = lo.concat(M === null ? [] : p !== null ? [c('<=', ver(M, m, p, x[4] ? x[4].split('.') : []))]
          : [c('<', m === null ? syn(M + 1, 0, 0) : syn(M, m + 1, 0))]);
      } else if (part) {
        var toks = part.replace(/(<=|>=|<|>|=|~|\^)\s+/g, '$1').split(/\s+/);
        for (var i = 0; i < toks.length; i++) {
          var t = /^(<=|>=|<|>|=|~>?|\^)?(.*)$/.exec(toks[i]), cs = piece((t[1] || '').replace('~>', '~'), t[2].replace(/^v/i, ''));
          if (!cs) return false;
          set = set.concat(cs);
        }
      }
      sets.push(set);
      return true;
    });
    return ok ? sets : null;
  }

  function test(set, v) {
    var all = set.every(function (k) {
      var d = cmp(v, k.v);
      return k.op === '=' ? d === 0 : k.op === '>' ? d > 0 : k.op === '>=' ? d >= 0 : k.op === '<' ? d < 0 : d <= 0;
    });
    if (!all || !v.pre.length) return all;
    // pré-lançamento só entra se a faixa citar um da mesma versão
    return set.some(function (k) { return k.v.pre.length && !k.v.synth && k.v.M === v.M && k.v.m === v.m && k.v.p === v.p; });
  }

  // true/false, ou null se a versão ou a faixa não valem
  function satisfies(v, r) {
    var x = parse(v), sets = range(r);
    if (!x || !sets) return null;
    return sets.some(function (s) { return test(s, x); });
  }

  return { parse: parse, valid: valid, str: str, compare: compare, satisfies: satisfies, range: range };
})();
