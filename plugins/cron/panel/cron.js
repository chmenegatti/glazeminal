// cron.js: expressão cron de 5 campos (como o cron do Vixie): explicação
// em português e próximas execuções no fuso local
var GlzCron = (function () {
  'use strict';

  var MONTHS = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro'];
  var DAYS = ['domingo', 'segunda', 'terça', 'quarta', 'quinta', 'sexta', 'sábado'];
  var MON_NAMES = { jan: 1, feb: 2, fev: 2, mar: 3, apr: 4, abr: 4, may: 5, mai: 5, jun: 6, jul: 7, aug: 8, ago: 8,
    sep: 9, set: 9, oct: 10, out: 10, nov: 11, dec: 12, dez: 12 };
  var DOW_NAMES = { sun: 0, dom: 0, mon: 1, seg: 1, tue: 2, ter: 2, wed: 3, qua: 3, thu: 4, qui: 4, fri: 5, sex: 5, sat: 6, sab: 6, 'sáb': 6 };
  var FIELDS = [
    { name: 'minuto', min: 0, max: 59 },
    { name: 'hora', min: 0, max: 23 },
    { name: 'dia', min: 1, max: 31 },
    { name: 'mês', min: 1, max: 12, names: MON_NAMES },
    { name: 'dia-da-semana', min: 0, max: 7, names: DOW_NAMES }
  ];
  var MACROS = { '@yearly': '0 0 1 1 *', '@annually': '0 0 1 1 *', '@monthly': '0 0 1 * *', '@weekly': '0 0 * * 0',
    '@daily': '0 0 * * *', '@midnight': '0 0 * * *', '@hourly': '0 * * * *' };

  function fail(msg) { throw { cron: msg }; }

  function value(f, s) {
    var low = s.toLowerCase();
    if (f.names && Object.prototype.hasOwnProperty.call(f.names, low)) return f.names[low];
    if (!/^\d+$/.test(s)) fail(f.name + ': não entendi "' + s + '"');
    var n = +s;
    if (n < f.min || n > f.max) fail(f.name + ': ' + n + ' fora de ' + f.min + '–' + f.max);
    return n;
  }

  // um campo: lista de itens {kind: all|one|range, a, b, step} e o conjunto
  // de valores (dia-da-semana 7 vira 0)
  function field(f, text) {
    var items = [], set = {};
    text.split(',').forEach(function (part) {
      var m = /^([^/]+)(?:\/(\d+))?$/.exec(part);
      if (!m) fail(f.name + ': não entendi "' + part + '"');
      var step = m[2] === undefined ? 0 : +m[2], it;
      if (m[2] !== undefined && step === 0) fail(f.name + ': passo 0');
      if (m[1] === '*') it = { kind: 'all', a: f.min, b: f.name === 'dia-da-semana' ? 6 : f.max };
      else if (m[1].indexOf('-') > 0) {
        var ab = m[1].split('-');
        if (ab.length !== 2) fail(f.name + ': não entendi "' + part + '"');
        it = { kind: 'range', a: value(f, ab[0]), b: value(f, ab[1]) };
        if (it.a > it.b) fail(f.name + ': faixa ' + m[1] + ' ao contrário');
      } else {
        it = { kind: 'one', a: value(f, m[1]) };
        it.b = step ? f.max : it.a;
      }
      it.step = step;
      for (var v = it.a; v <= it.b; v += step || 1) set[f.name === 'dia-da-semana' ? v % 7 : v] = true;
      items.push(it);
    });
    return { items: items, set: set, star: text[0] === '*', text: text };
  }

  function parse(expr) {
    expr = expr.trim();
    if (expr[0] === '@') {
      var low = expr.toLowerCase();
      if (low === '@reboot') fail('@reboot roda só quando a máquina liga');
      if (!MACROS[low]) fail('não conheço ' + expr);
      expr = MACROS[low];
    }
    var parts = expr.split(/\s+/);
    if (parts.length !== 5) fail('cron tem 5 campos: minuto hora dia mês dia-da-semana');
    return parts.map(function (p, i) { return field(FIELDS[i], p); });
  }

  function guard(fn) {
    return function () {
      try { return fn.apply(null, arguments); } catch (e) { if (e && e.cron) return { error: e.cron }; throw e; }
    };
  }

  // ---- explicação ----

  function joinPt(a) { return a.length < 2 ? a.join('') : a.slice(0, -1).join(', ') + ' e ' + a[a.length - 1]; }
  function pad(n) { return (n < 10 ? '0' : '') + n; }
  function only(fl) { return fl.items.every(function (it) { return it.kind === 'one' && !it.step; }); }
  function plain(fl) { return fl.items.length === 1 && fl.items[0].kind === 'all' && !fl.items[0].step; }
  function every(fl) { return fl.items.length === 1 && fl.items[0].kind === 'all' && fl.items[0].step ? fl.items[0].step : 0; }
  function vals(fl) { return fl.items.map(function (it) { return it.a; }); }

  function minutePhrase(fl) {
    var n = every(fl);
    if (n) return 'a cada ' + n + ' minutos';
    if (only(fl)) return (fl.items.length > 1 ? 'nos minutos ' : 'no minuto ') + joinPt(vals(fl));
    return 'nos minutos ' + joinPt(fl.items.map(function (it) { return item(it, String); }));
  }
  function hourPhrase(fl) {
    var n = every(fl);
    if (n) return 'a cada ' + n + ' horas';
    return joinPt(fl.items.map(function (it) {
      if (it.kind === 'range') return 'das ' + it.a + 'h às ' + it.b + 'h' + (it.step ? ' a cada ' + it.step + ' horas' : '');
      if (it.step) return 'a partir das ' + it.a + 'h a cada ' + it.step + ' horas';
      return 'às ' + it.a + 'h';
    }));
  }
  function item(it, name) {
    var s = it.kind === 'range' ? name(it.a) + ' a ' + name(it.b) : it.kind === 'all' ? 'todos' : name(it.a);
    return s + (it.step ? ' a cada ' + it.step : '');
  }
  function domPhrase(fl) {
    var n = every(fl);
    if (n) return 'a cada ' + n + ' dias';
    return (fl.items.length > 1 || fl.items[0].kind !== 'one' ? 'nos dias ' : 'no dia ') + joinPt(fl.items.map(function (it) { return item(it, String); })) + ' do mês';
  }
  function monthPhrase(fl) {
    var n = every(fl);
    if (n) return 'a cada ' + n + ' meses';
    var name = function (m) { return MONTHS[m - 1]; };
    if (fl.items.length === 1 && fl.items[0].kind === 'range' && !fl.items[0].step) return 'de ' + name(fl.items[0].a) + ' a ' + name(fl.items[0].b);
    return 'em ' + joinPt(fl.items.map(function (it) { return item(it, name); }));
  }
  function dowPhrase(fl) {
    var day = function (d) { return DAYS[d % 7]; };
    if (fl.items.length === 1 && fl.items[0].kind === 'range' && !fl.items[0].step) return 'de ' + day(fl.items[0].a) + ' a ' + day(fl.items[0].b);
    return joinPt(fl.items.map(function (it) {
      if (it.kind === 'one' && !it.step) { var d = it.a % 7; return (d === 0 || d === 6 ? 'aos ' : 'às ') + DAYS[d] + 's'; }
      return item(it, day);
    }));
  }

  function explain(expr) {
    var f = parse(expr), mi = f[0], h = f[1], parts = [];
    if (plain(mi) && plain(h)) parts.push('a cada minuto');
    else if (every(mi) && plain(h)) parts.push('a cada ' + every(mi) + ' minutos');
    else if (only(mi) && only(h) && mi.items.length * h.items.length <= 6) {
      var times = [];
      vals(h).sort(function (a, b) { return a - b; }).forEach(function (hh) {
        vals(mi).sort(function (a, b) { return a - b; }).forEach(function (mm) { times.push(pad(hh) + ':' + pad(mm)); });
      });
      parts.push('às ' + joinPt(times));
    } else if (only(mi) && mi.items.length === 1 && plain(h)) parts.push('no minuto ' + mi.items[0].a + ' de cada hora');
    else parts.push(minutePhrase(mi) + (plain(h) ? '' : ', ' + hourPhrase(h)));
    var dom = f[2], mon = f[3], dow = f[4];
    if (!dom.star && !dow.star) parts.push(domPhrase(dom) + ' ou ' + dowPhrase(dow));
    else if (!plain(dom)) parts.push(domPhrase(dom));
    if (!plain(mon)) parts.push(monthPhrase(mon));
    if (dom.star && !plain(dow)) parts.push(dowPhrase(dow));
    else if (!dom.star && dow.star && !plain(dow)) {
      // dia do mês fixo e dia da semana com * no começo: valem os dois (E)
      var ds = [];
      for (var d = 0; d < 7; d++) if (dow.set[d]) ds.push(DAYS[d]);
      parts.push('se cair em ' + (ds.length < 2 ? ds.join('') : ds.slice(0, -1).join(', ') + ' ou ' + ds[ds.length - 1]));
    }
    return parts.join(', ');
  }

  // ---- próximas execuções ----

  // as n próximas depois de from (ms), em até 10 anos; [] se nunca
  function next(expr, from, n) {
    var f = parse(expr), out = [], d = new Date(from), end = from + 10 * 366 * 864e5, guardN = 0;
    d.setSeconds(0, 0);
    d.setMinutes(d.getMinutes() + 1);
    function dayOk() {
      var a = f[2].set[d.getDate()], b = f[4].set[d.getDay()];
      return f[2].star || f[4].star ? a && b : a || b;
    }
    while (out.length < n && d.getTime() <= end && guardN++ < 500000) {
      var before = d.getTime();
      if (!f[3].set[d.getMonth() + 1]) { d.setMonth(d.getMonth() + 1, 1); d.setHours(0, 0, 0, 0); }
      else if (!dayOk()) { d.setDate(d.getDate() + 1); d.setHours(0, 0, 0, 0); }
      else if (!f[1].set[d.getHours()]) d.setHours(d.getHours() + 1, 0, 0, 0);
      else if (!f[0].set[d.getMinutes()]) d.setMinutes(d.getMinutes() + 1, 0, 0);
      else { out.push(d.getTime()); d.setMinutes(d.getMinutes() + 1, 0, 0); }
      // horário de verão pode fazer o relógio voltar: anda pelo menos 1 minuto
      if (d.getTime() <= before) d = new Date(before + 6e4);
    }
    return out;
  }

  return { explain: guard(explain), next: guard(next) };
})();
