// Atalhos: a tecla vira um "chord" no formato do config.toml
// (ctrl+alt+shift+meta+<tecla>) e o Keymap diz que ação ele dispara.
import type { Shortcut, WindowAction } from './input';

/** Padrão até a config chegar; tem que bater com config.Default() no Go
 * (TestDefaultKeysMatchUI confere). */
export const DEFAULT_KEYS: Record<string, string[]> = {
  close: ['ctrl+shift+w'],
  command_palette: ['ctrl+shift+p'],
  copy: ['ctrl+shift+c'],
  copy_output: [],
  focus_down: ['alt+down'],
  focus_left: ['alt+left'],
  focus_right: ['alt+right'],
  focus_up: ['alt+up'],
  font_down: ['ctrl+minus'],
  font_reset: ['ctrl+0'],
  font_up: ['ctrl+equal', 'ctrl+shift+equal', 'ctrl+plus'],
  help: ['f1'],
  hints: ['ctrl+shift+h'],
  new_tab: ['ctrl+shift+t'],
  paste: ['ctrl+shift+v'],
  player: ['ctrl+shift+m'],
  preferences: ['ctrl+comma'],
  profile_switch: ['ctrl+shift+comma'],
  prompt_next: ['ctrl+shift+down'],
  prompt_prev: ['ctrl+shift+up'],
  search: ['ctrl+shift+f'],
  split_down: ['ctrl+alt+d', 'ctrl+shift+o'],
  split_right: ['ctrl+alt+r', 'ctrl+shift+e'],
  sync: ['ctrl+alt+s'],
  tab_next: ['ctrl+pagedown'],
  tab_prev: ['ctrl+pageup'],
  theme_switch: ['ctrl+shift+period'],
  zoom: ['ctrl+shift+x'],
};

const NAMED: Record<string, string> = {
  ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down',
  PageUp: 'pageup', PageDown: 'pagedown', Home: 'home', End: 'end', Tab: 'tab',
  Enter: 'enter', NumpadEnter: 'enter', Space: 'space', Insert: 'insert', Delete: 'delete',
  Equal: 'equal', Minus: 'minus', Comma: 'comma', Period: 'period', NumpadAdd: 'plus', NumpadSubtract: 'minus',
  Escape: 'escape', Backspace: 'backspace',
};

function keyName(code: string): string {
  if (code.startsWith('Key') && code.length === 4) return code.slice(3).toLowerCase();
  if (code.startsWith('Digit') && code.length === 6) return code.slice(5);
  if (code.startsWith('Numpad') && code.length === 7 && code[6] >= '0' && code[6] <= '9') return code.slice(6);
  if (/^F([1-9]|1[0-2])$/.test(code)) return code.toLowerCase();
  return NAMED[code] ?? code.toLowerCase();
}

export function chordOf(e: KeyboardEvent): string {
  return (e.ctrlKey ? 'ctrl+' : '') + (e.altKey ? 'alt+' : '') + (e.shiftKey ? 'shift+' : '') +
    (e.metaKey ? 'meta+' : '') + keyName(e.code);
}

const ACTIONS: Record<string, WindowAction | Shortcut> = {
  new_tab: { action: 'new-tab' },
  close: { action: 'close' },
  split_right: { action: 'split', dir: 0 },
  split_down: { action: 'split', dir: 1 },
  zoom: { action: 'zoom' },
  sync: { action: 'sync' },
  tab_next: { action: 'tab-next' },
  tab_prev: { action: 'tab-prev' },
  focus_left: { action: 'neighbor', side: 0 },
  focus_right: { action: 'neighbor', side: 1 },
  focus_up: { action: 'neighbor', side: 2 },
  focus_down: { action: 'neighbor', side: 3 },
  copy: 'copy',
  paste: 'paste',
  font_up: 'fontUp',
  font_down: 'fontDown',
  font_reset: 'fontReset',
  search: 'search',
  hints: 'hints',
  help: 'help',
  preferences: 'preferences',
  profile_switch: 'profileSwitch',
  theme_switch: 'themeSwitch',
  command_palette: 'commandPalette',
  prompt_prev: 'promptPrev',
  prompt_next: 'promptNext',
  player: 'player',
};

/** Ação de janela de um nome do [keys] (split_right → split dir 0), ou null. */
export function windowAction(name: string): WindowAction | null {
  const a = ACTIONS[name];
  return a && typeof a !== 'string' ? a : null;
}

/** Atalho local (fonte, colar, busca…) de um nome do [keys], ou null. */
export function shortcutFor(name: string): Shortcut | null {
  const a = ACTIONS[name];
  return typeof a === 'string' ? a : null;
}

export class Keymap {
  private byChord = new Map<string, WindowAction | Shortcut>();

  constructor(keys: Record<string, string[]>) {
    for (const [name, chords] of Object.entries(keys)) {
      const a = ACTIONS[name];
      if (!a) continue;
      for (const c of chords) if (!this.byChord.has(c)) this.byChord.set(c, a);
    }
  }

  action(e: KeyboardEvent): WindowAction | Shortcut | null {
    return this.byChord.get(chordOf(e)) ?? null;
  }
}
