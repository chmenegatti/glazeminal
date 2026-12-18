// Painel do plugin snippets: lista com busca; colar, novo, editar, apagar.
(function () {
  'use strict';
  var S = GlzSnippets;
  var main = document.getElementById('main');
  var q = document.getElementById('q');
  var all = [];
  var shown = [];
  var sel = 0;
  var editing = null; // snippet em edição (ou {} para novo)

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  function fail(e) { glz.toast(e && e.message ? e.message : String(e)); }

  function load() {
    return glz.storage.keys().then(function (keys) {
      var vals = {};
      return Promise.all(keys.filter(function (k) { return k.slice(0, 2) === 's:'; }).map(function (k) {
        return glz.storage.get(k).then(function (v) { vals[k] = v; });
      })).then(function () {
        all = S.sortSnippets(S.fromStore(Object.keys(vals), function (k) { return vals[k]; }));
        if (!editing) drawList();
      });
    }).catch(fail);
  }

  function drawList() {
    editing = null;
    q.autofocus = true; // glz.js foca o [autofocus] quando o painel ganha o foco
    main.textContent = '';
    shown = all.filter(function (s) { return S.match(s, q.value); });
    sel = Math.min(sel, Math.max(0, shown.length - 1));
    if (!shown.length) {
      main.appendChild(el('p', 'hint', all.length ? 'Nada casa com a busca.' : 'Nenhum snippet. Use “Novo” ou “Salvar seleção como snippet” na paleta.'));
      return;
    }
    var ul = el('ul');
    shown.forEach(function (s, i) {
      var li = el('li', i === sel ? 'sel' : '');
      var acts = el('span', 'acts');
      var ed = el('button', '', 'Editar');
      var del = el('button', '', 'Apagar');
      ed.addEventListener('click', function (e) { e.stopPropagation(); drawForm(s); });
      del.addEventListener('click', function (e) {
        e.stopPropagation();
        if (del.dataset.confirm) {
          glz.storage.set('s:' + s.id, null).then(load).catch(fail);
        } else { del.dataset.confirm = '1'; del.textContent = 'Confirmar'; }
      });
      acts.append(ed, del);
      li.append(acts, el('div', 'name', s.name), el('div', 'cmd', s.cmd));
      if (s.tags.length) li.appendChild(el('div', 'tags', s.tags.map(function (t) { return '#' + t; }).join(' ')));
      li.addEventListener('click', function () { paste(s); });
      ul.appendChild(li);
    });
    main.appendChild(ul);
    var cur = ul.children[sel];
    if (cur && cur.scrollIntoView) cur.scrollIntoView({ block: 'nearest' });
  }

  function paste(s) {
    glz.paste(s.cmd).catch(fail);
  }

  function drawForm(s) {
    editing = s || {};
    main.textContent = '';
    // div, não <form>: o iframe é sandbox sem allow-forms (submit não dispara)
    var f = el('div', 'form');
    var name = el('input');
    name.value = editing.name || '';
    name.required = true;
    var cmd = el('textarea');
    cmd.value = editing.cmd || '';
    cmd.required = true;
    var tags = el('input');
    tags.value = (editing.tags || []).join(' ');
    var l1 = el('label', '', 'Nome'); l1.appendChild(name);
    var l2 = el('label', '', 'Comando'); l2.appendChild(cmd);
    // várias linhas só colam com bracketed paste; sem ele o terminal recusa
    var note = el('div', 'note', 'Várias linhas: só cola em shell que protege a colagem (bash, zsh, fish). Em sh, REPLs e afins, o terminal recusa.');
    function checkLines() { note.hidden = !/\n/.test(cmd.value.replace(/\s+$/, '')); }
    cmd.addEventListener('input', checkLines);
    checkLines();
    var l3 = el('label', '', 'Tags (separe por espaço)'); l3.appendChild(tags);
    var row = el('div', 'row');
    var cancel = el('button', '', 'Cancelar');
    cancel.type = 'button';
    var save = el('button', 'primary', 'Salvar');
    save.type = 'button';
    row.append(cancel, save);
    f.append(l1, l2, note, l3, row);
    cancel.addEventListener('click', drawList);
    function submit() {
      if (!name.value.trim() || !cmd.value.trim()) return;
      var id = editing.id || S.newID();
      glz.storage.set('s:' + id, { name: name.value.trim(), cmd: cmd.value.replace(/\s+$/, ''), tags: S.parseTags(tags.value) })
        .then(function () { editing = null; return load(); })
        .then(function () { glz.toast('Snippet salvo'); })
        .catch(fail);
    }
    save.addEventListener('click', submit);
    f.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') { e.preventDefault(); drawList(); }
      // Enter grava (no textarea do comando, Enter é quebra de linha)
      else if (e.key === 'Enter' && e.target !== cmd) { e.preventDefault(); submit(); }
    });
    main.appendChild(f);
    var first = editing.cmd ? name : cmd;
    q.autofocus = false;
    first.autofocus = true;
    first.focus();
  }

  q.addEventListener('input', function () { sel = 0; drawList(); });
  q.addEventListener('keydown', function (e) {
    if (e.key === 'ArrowDown') { sel = Math.min(sel + 1, shown.length - 1); drawList(); e.preventDefault(); }
    else if (e.key === 'ArrowUp') { sel = Math.max(sel - 1, 0); drawList(); e.preventDefault(); }
    else if (e.key === 'Enter' && shown[sel]) { paste(shown[sel]); e.preventDefault(); }
    else if (e.key === 'Escape' && q.value) { q.value = ''; drawList(); e.preventDefault(); }
  });
  document.getElementById('new').addEventListener('click', function () { drawForm(null); });

  glz.on('open', function (d) {
    if (d && d.mode === 'new') drawForm({ cmd: d.cmd || '' });
    else { if (editing) drawList(); q.focus(); }
  });
  glz.on('storage', function () { load(); });
  load().then(function () { q.focus(); });
})();
