// color.js: cores CSS (hex, rgb, hsl, nomes) em {r, g, b, a}
var GlzColor = (function () {
  'use strict';
  var NAMES = {
    black: '000000', white: 'ffffff', red: 'ff0000', lime: '00ff00', green: '008000', blue: '0000ff', yellow: 'ffff00',
    cyan: '00ffff', aqua: '00ffff', magenta: 'ff00ff', fuchsia: 'ff00ff', gray: '808080', grey: '808080', silver: 'c0c0c0',
    maroon: '800000', olive: '808000', navy: '000080', purple: '800080', teal: '008080', orange: 'ffa500', pink: 'ffc0cb',
    brown: 'a52a2a', gold: 'ffd700', indigo: '4b0082', violet: 'ee82ee', coral: 'ff7f50', salmon: 'fa8072', tomato: 'ff6347',
    crimson: 'dc143c', khaki: 'f0e68c', orchid: 'da70d6', plum: 'dda0dd', tan: 'd2b48c', turquoise: '40e0d0', beige: 'f5f5dc',
    chocolate: 'd2691e', darkgray: 'a9a9a9', lightgray: 'd3d3d3', skyblue: '87ceeb', steelblue: '4682b4', rebeccapurple: '663399'
  };

  function hex(h) {
    if (!/^[0-9a-f]+$/i.test(h) || [3, 4, 6, 8].indexOf(h.length) < 0) return null;
    if (h.length < 5) h = h.replace(/./g, '$&$&');
    var n = function (i) { return parseInt(h.substr(i, 2), 16); };
    return { r: n(0), g: n(2), b: n(4), a: h.length === 8 ? n(6) / 255 : 1 };
  }

  // número CSS: "50%" vira fração de max; null se fora de 0..max
  function num(s, max) {
    var m = /^(-?\d*\.?\d+)(%?)$/.exec(s);
    if (!m) return null;
    var v = m[2] ? (+m[1] / 100) * max : +m[1];
    return v < 0 || v > max + 1e-9 ? null : v;
  }

  function hsl2rgb(h, s, l) {
    var c = (1 - Math.abs(2 * l - 1)) * s, hp = (((h % 360) + 360) % 360) / 60, x = c * (1 - Math.abs((hp % 2) - 1)), m = l - c / 2;
    var t = hp < 1 ? [c, x, 0] : hp < 2 ? [x, c, 0] : hp < 3 ? [0, c, x] : hp < 4 ? [0, x, c] : hp < 5 ? [x, 0, c] : [c, 0, x];
    return t.map(function (v) { return Math.round((v + m) * 255); });
  }

  // a cor inteira (sem texto em volta); null se não for cor
  function parse(s) {
    s = s.trim().toLowerCase();
    if (NAMES[s]) return hex(NAMES[s]);
    if (s[0] === '#') return hex(s.slice(1));
    // sem #: 6 ou 8 dígitos, ou 3/4 com alguma letra ("123" não é cor)
    if (/^[0-9a-f]+$/.test(s) && (s.length === 6 || s.length === 8 || /[a-f]/.test(s))) return hex(s);
    var f = /^(rgba?|hsla?)\((.*)\)$/.exec(s);
    if (!f) return null;
    var parts = f[2].trim().split(/\s*\/\s*|\s*,\s*|\s+/);
    if (parts.length < 3 || parts.length > 4) return null;
    var a = parts.length === 4 ? num(parts[3], 1) : 1, out;
    if (a === null) return null;
    if (f[1][0] === 'r') {
      var c = parts.slice(0, 3).map(function (p) { return num(p, 255); });
      if (c.indexOf(null) >= 0) return null;
      out = c.map(Math.round);
    } else {
      // ângulo: grau (padrão), turn, rad ou grad
      var am = /^(-?\d*\.?\d+)(deg|turn|rad|grad)?$/.exec(parts[0]);
      var h = am ? +am[1] * { deg: 1, turn: 360, rad: 180 / Math.PI, grad: 0.9 }[am[2] || 'deg'] : NaN, sat = /%$/.test(parts[1]) ? num(parts[1], 1) : null, lig = /%$/.test(parts[2]) ? num(parts[2], 1) : null;
      if (isNaN(h) || sat === null || lig === null) return null;
      out = hsl2rgb(h, sat, lig);
    }
    return { r: out[0], g: out[1], b: out[2], a: a };
  }

  // a primeira cor no meio de um texto ("color: #f80;")
  function find(s) {
    var c = parse(s);
    if (c) return c;
    var m = /#[0-9a-f]{3,8}\b|(?:rgba?|hsla?)\([^)]*\)/i.exec(s);
    return m ? parse(m[0]) : null;
  }

  function h2(n) { return ('0' + n.toString(16)).slice(-2); }
  function alpha(a) { return String(Math.round(a * 1000) / 1000); }

  function formats(c) {
    var r = c.r / 255, g = c.g / 255, b = c.b / 255, max = Math.max(r, g, b), min = Math.min(r, g, b), d = max - min;
    var l = (max + min) / 2, s = d === 0 ? 0 : d / (1 - Math.abs(2 * l - 1)), h = 0;
    if (d) h = max === r ? ((g - b) / d) % 6 : max === g ? (b - r) / d + 2 : (r - g) / d + 4;
    h = Math.round(h * 60);
    if (h < 0) h += 360;
    var opaque = c.a >= 1, hx = h2(c.r) + h2(c.g) + h2(c.b);
    var rows = [
      { label: 'HEX', value: '#' + hx + (opaque ? '' : h2(Math.round(c.a * 255))) },
      { label: 'RGB', value: opaque ? 'rgb(' + c.r + ', ' + c.g + ', ' + c.b + ')' : 'rgba(' + c.r + ', ' + c.g + ', ' + c.b + ', ' + alpha(c.a) + ')' },
      { label: 'HSL', value: (opaque ? 'hsl(' : 'hsla(') + h + ', ' + Math.round(s * 100) + '%, ' + Math.round(l * 100) + '%' + (opaque ? ')' : ', ' + alpha(c.a) + ')') }
    ];
    if (opaque) {
      for (var k in NAMES) if (NAMES[k] === hx) { rows.push({ label: 'Nome', value: k }); break; }
    }
    return rows;
  }

  return { parse: parse, find: find, formats: formats };
})();
