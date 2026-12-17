// Ajuda (F1): todos os atalhos, com as teclas da config em vigor, mais o
// que não é configurável (mouse, busca, hints) e onde fica a configuração.

export interface HelpRow { label: string; keys: string[]; action?: string }
export interface HelpSection { title: string; rows: HelpRow[] }

const KEY_NAMES: Record<string, string> = {
  ctrl: 'Ctrl', alt: 'Alt', shift: 'Shift', meta: 'Super',
  left: '←', right: '→', up: '↑', down: '↓',
  pageup: 'PageUp', pagedown: 'PageDown', home: 'Home', end: 'End', tab: 'Tab',
  enter: 'Enter', space: 'Espaço', insert: 'Insert', delete: 'Delete',
  equal: '=', minus: '-', comma: ',', period: '.', plus: '+', escape: 'Esc', backspace: 'Backspace',
};

/** "ctrl+shift+t" → "Ctrl+Shift+T" */
export function formatChord(chord: string): string {
  return chord.split('+').map((p) => KEY_NAMES[p] ?? (p.length <= 3 ? p.toUpperCase() : p)).join('+');
}

type Spec = [label: string, actionOrKeys: string | string[]];

export const HELP_SECTIONS: [string, Spec[]][] = [
  ['Abas e painéis', [
    ['Nova aba', 'new_tab'],
    ['Fechar o painel', 'close'],
    ['Dividir lado a lado', 'split_right'],
    ['Dividir em cima e embaixo', 'split_down'],
    ['Foco no painel à esquerda', 'focus_left'],
    ['Foco no painel à direita', 'focus_right'],
    ['Foco no painel de cima', 'focus_up'],
    ['Foco no painel de baixo', 'focus_down'],
    ['Maximizar ou restaurar o painel', 'zoom'],
    ['Aba anterior', 'tab_prev'],
    ['Próxima aba', 'tab_next'],
    ['Sincronizar a digitação nos painéis da aba', 'sync'],
    ['Mover o painel para um lado de outro', ['Ctrl+Shift+arrastar']],
    ['Redimensionar painéis', ['arrastar a divisória']],
  ]],
  ['Texto e histórico', [
    ['Copiar a seleção', 'copy'],
    ['Colar', 'paste'],
    ['Copiar saída do último comando', 'copy_output'],
    ['Rolar o histórico uma página', ['Shift+PageUp', 'Shift+PageDown']],
    ['Buscar no histórico', 'search'],
    ['Prompt anterior', 'prompt_prev'],
    ['Próximo prompt', 'prompt_next'],
    ['Aumentar a fonte', 'font_up'],
    ['Diminuir a fonte', 'font_down'],
    ['Fonte no tamanho da config', 'font_reset'],
  ]],
  ['Links', [
    ['Hints: URLs, caminhos, hashes e IPs da tela', 'hints'],
    ['Abrir link', ['Ctrl+clique']],
  ]],
  ['Mouse', [
    ['Selecionar', ['arrastar']],
    ['Selecionar palavra / linha', ['duplo clique', 'triplo clique']],
    ['Selecionar bloco retangular', ['Alt+arrastar']],
    ['Selecionar em programa que usa o mouse (vim, htop)', ['Shift+arrastar']],
    ['Colar a seleção', ['botão do meio']],
    ['Menu: copiar, colar, links, dividir, abas, configuração', ['botão direito']],
    ['Menu em programa que usa o mouse (vim, htop)', ['Shift+botão direito']],
    ['Rolar o histórico', ['roda']],
  ]],
  ['Na busca', [
    ['Ocorrência mais antiga', ['Enter']],
    ['Ocorrência mais nova', ['Shift+Enter']],
    ['Fechar a busca', ['Esc']],
  ]],
  ['Nos hints', [
    ['Abrir (URL ou caminho que existe)', ['letra do rótulo']],
    ['Copiar', ['Shift+letra']],
    ['Cancelar', ['Esc']],
  ]],
  ['Ajuda', [
    ['Paleta de comandos', 'command_palette'],
    ['Mostrar ou fechar esta ajuda', 'help'],
    ['Mostrar ou esconder o player', 'player'],
    ['Preferências', 'preferences'],
    ['Trocar perfil', 'profile_switch'],
    ['Trocar tema', 'theme_switch'],
  ]],
];

/** Seções da ajuda com as teclas de keys (a config em vigor). */
export function helpSections(keys: Record<string, string[]>): HelpSection[] {
  return HELP_SECTIONS.map(([title, specs]) => ({
    title,
    rows: specs.map(([label, a]) => typeof a === 'string'
      ? { label, action: a, keys: (keys[a] ?? []).map(formatChord) }
      : { label, keys: a }),
  }));
}

export const HELP_NOTES = [
  'Configuração em ~/.config/glazeminal/config.toml, aplicada ao salvar: tema, fonte, cursor, histórico, shell, avisos e atalhos ([keys]). Referência em docs/config.md.',
  'Temas próprios em ~/.config/glazeminal/themes/ (um .toml por tema).',
  'Shell integration (bash, zsh, fish): marca prompts e comandos; um comando de notify_after segundos (padrão 10) que termina fora de vista gera notificação e um ponto na aba.',
  'Painel ou aba nova abre no diretório do painel em foco.',
];

/** A janela de ajuda sobre o terminal. Fecha com Esc, com a tecla da ajuda
 * ou clicando fora. */
export class HelpOverlay {
  private el: HTMLDivElement;

  constructor(keys: Record<string, string[]>, private onClose: () => void, version = '') {
    this.el = document.createElement('div');
    this.el.className = 'help-overlay';
    this.el.addEventListener('mousedown', (e) => {
      if (e.target === this.el) { e.preventDefault(); this.onClose(); }
    });
    const box = document.createElement('div');
    box.className = 'help';
    box.setAttribute('role', 'dialog');
    box.setAttribute('aria-label', 'Atalhos e ajuda');
    const h = document.createElement('h2');
    h.textContent = 'Atalhos e ajuda';
    const hint = document.createElement('span');
    hint.className = 'help-close';
    hint.textContent = 'Esc fecha';
    h.appendChild(hint);
    box.appendChild(h);
    const grid = document.createElement('div');
    grid.className = 'help-grid';
    for (const s of helpSections(keys)) {
      const sec = document.createElement('section');
      const t = document.createElement('h3');
      t.textContent = s.title;
      sec.appendChild(t);
      for (const r of s.rows) {
        const row = document.createElement('div');
        row.className = 'help-row';
        const l = document.createElement('span');
        l.textContent = r.label;
        const k = document.createElement('span');
        k.className = 'help-keys';
        if (r.keys.length === 0) {
          k.textContent = 'sem atalho';
          k.classList.add('none');
        }
        r.keys.forEach((key, i) => {
          if (i > 0) k.append(' ');
          const kbd = document.createElement('kbd');
          kbd.textContent = key;
          k.appendChild(kbd);
        });
        row.append(l, k);
        sec.appendChild(row);
      }
      grid.appendChild(sec);
    }
    box.appendChild(grid);
    const notes = document.createElement('ul');
    notes.className = 'help-notes';
    for (const n of HELP_NOTES) {
      const li = document.createElement('li');
      li.textContent = n;
      notes.appendChild(li);
    }
    box.appendChild(notes);
    if (version) {
      const v = document.createElement('p');
      v.className = 'help-version';
      v.textContent = `Glazeminal ${version}`;
      box.appendChild(v);
    }
    this.el.appendChild(box);
    document.body.appendChild(this.el);
  }

  destroy(): void { this.el.remove(); }
}

/** versão do app, que o Go põe na URL da página (?v=…); vazia no webrun */
export function appVersion(search: string): string {
  return new URLSearchParams(search).get('v') ?? '';
}
