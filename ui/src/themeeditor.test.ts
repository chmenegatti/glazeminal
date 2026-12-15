// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { parseHex, ThemeEditor } from './themeeditor';
import type { ThemeInfo } from './themeswitch';

const ansi = Array.from({ length: 16 }, (_, i) => i * 0x010101);
const dracula: ThemeInfo = { name: 'dracula', title: 'Dracula', fg: 0xf8f8f2, bg: 0x282a36, cursor: 0xf8f8f2, selection: 0x44475a, ansi, user: false };

describe('parseHex', () => {
  it('aceita #rrggbb, sem #, maiúsculas e espaços', () => {
    expect(parseHex(' #FF0000 ')).toBe(0xff0000);
    expect(parseHex('ff0000')).toBe(0xff0000);
  });
  it('recusa 3 dígitos e letras inválidas', () => {
    expect(parseHex('#f00')).toBeNull();
    expect(parseHex('#gg0000')).toBeNull();
  });
});

describe('ThemeEditor', () => {
  let sent: Record<string, unknown>[];
  let done: number;
  let queued: (() => void)[];
  let frame: (f: () => void) => void;
  const mk = (base = dracula) => {
    const e = new ThemeEditor(base, (m) => sent.push(m as Record<string, unknown>), () => done++, frame);
    document.body.append(e.el);
    return e;
  };
  const hex = (k: string) => document.querySelector<HTMLInputElement>(`[data-key="${k}"] .te-hex`)!;
  const swatch = (k: string) => document.querySelector<HTMLInputElement>(`[data-key="${k}"] input[type=color]`)!;
  const type = (el: HTMLInputElement, v: string) => { el.value = v; el.dispatchEvent(new Event('input')); };
  const name = () => document.querySelector<HTMLInputElement>('.te-name-input')!;
  const btn = (cls: string) => document.querySelector<HTMLButtonElement>(cls)!;
  const previews = () => sent.filter((m) => m.t === 'theme-preview');

  beforeEach(() => {
    sent = [];
    done = 0;
    queued = [];
    frame = (f) => f();
  });
  afterEach(() => document.body.replaceChildren());

  it('nome inicial: cópia do tema de fábrica, ou o próprio nome', () => {
    mk();
    expect(name().value).toBe('Dracula (cópia)');
    document.body.replaceChildren();
    mk({ ...dracula, name: 'meu', title: 'Meu', user: true });
    expect(name().value).toBe('Meu');
  });

  it('20 cores com os valores da base', () => {
    mk();
    expect(document.querySelectorAll('input[type=color]').length).toBe(20);
    expect(document.querySelectorAll('.te-hex').length).toBe(20);
    expect(hex('bg').value).toBe('#282a36');
    expect(swatch('selection').value).toBe('#44475a');
    expect(hex('ansi15').value).toBe('#0f0f0f');
  });

  it('hex válido faz prévia e acerta o seletor', () => {
    mk();
    type(hex('bg'), '#101010');
    const p = previews().at(-1)!;
    expect((p.colors as { bg: number }).bg).toBe(0x101010);
    expect((p.colors as { fg: number }).fg).toBe(0xf8f8f2);
    expect((p.colors as { ansi: number[] }).ansi).toHaveLength(16);
    expect(swatch('bg').value).toBe('#101010');
  });

  it('seletor de cor faz prévia e acerta o hex', () => {
    mk();
    type(swatch('ansi1'), '#abcdef');
    expect((previews().at(-1)!.colors as { ansi: number[] }).ansi[1]).toBe(0xabcdef);
    expect(hex('ansi1').value).toBe('#abcdef');
  });

  it('hex inválido marca o campo e não faz prévia', () => {
    mk();
    type(hex('bg'), '#12');
    expect(hex('bg').classList.contains('invalid')).toBe(true);
    expect(previews()).toEqual([]);
  });

  it('uma prévia por quadro, com o último valor', () => {
    frame = (f) => { queued.push(f); };
    mk();
    type(hex('bg'), '#101010');
    type(hex('bg'), '#202020');
    expect(previews()).toEqual([]);
    queued.forEach((f) => f());
    expect(previews()).toHaveLength(1);
    expect((previews()[0].colors as { bg: number }).bg).toBe(0x202020);
  });

  it('Salvar como manda o nome, as cores e a base, uma vez só', () => {
    const e = mk();
    btn('.te-save').click();
    expect(sent.at(-1)).toMatchObject({ t: 'theme-save', name: 'Dracula (cópia)', text: '' });
    expect((sent.at(-1)!.colors as { bg: number }).bg).toBe(0x282a36);
    expect(e.saving).toBe(true);
    btn('.te-save').click();
    expect(sent.filter((m) => m.t === 'theme-save')).toHaveLength(1);
  });

  it('tema próprio vai com a base', () => {
    mk({ ...dracula, name: 'meu', title: 'Meu', user: true });
    btn('.te-save').click();
    expect(sent.at(-1)).toMatchObject({ t: 'theme-save', name: 'Meu', text: 'meu' });
  });

  it('fail mostra o aviso e libera salvar', () => {
    const e = mk();
    btn('.te-save').click();
    e.fail('tema "x" já existe');
    expect(document.querySelector('.te-warn')!.textContent).toBe('tema "x" já existe');
    expect(e.saving).toBe(false);
    btn('.te-save').click();
    expect(sent.filter((m) => m.t === 'theme-save')).toHaveLength(2);
  });

  it('Cancelar volta ao tema e fecha; saved fecha sem prévia', () => {
    const e = mk();
    btn('.te-cancel').click();
    expect(sent.at(-1)).toEqual({ t: 'theme-preview', name: '' });
    expect(done).toBe(1);
    sent = [];
    e.saved();
    expect(sent).toEqual([]);
    expect(done).toBe(2);
  });

  it('Esc no editor cancela', () => {
    mk();
    name().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(sent.at(-1)).toEqual({ t: 'theme-preview', name: '' });
    expect(done).toBe(1);
  });

  it('prévia agendada não sai depois de cancelar', () => {
    frame = (f) => { queued.push(f); };
    mk();
    type(hex('bg'), '#101010');
    btn('.te-cancel').click();
    queued.forEach((f) => f());
    expect(sent.at(-1)).toEqual({ t: 'theme-preview', name: '' });
  });

  it('hex inválido impede salvar até ser corrigido', () => {
    mk();
    type(hex('bg'), '#12');
    expect(btn('.te-save').disabled).toBe(true);
    type(hex('bg'), '#123456');
    expect(btn('.te-save').disabled).toBe(false);
  });

  it('Enter no nome salva', () => {
    mk();
    name().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    expect(sent.at(-1)).toMatchObject({ t: 'theme-save', name: 'Dracula (cópia)' });
  });

  it('durante a gravação, Cancelar e Esc não fecham', () => {
    const e = mk();
    btn('.te-save').click();
    expect(btn('.te-cancel').disabled).toBe(true);
    name().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(done).toBe(0);
    e.fail('x');
    expect(btn('.te-cancel').disabled).toBe(false);
  });

  it('nome inicial dado (tema importado)', () => {
    const e = new ThemeEditor(dracula, (m) => sent.push(m as Record<string, unknown>), () => done++, frame, 'Importado X');
    document.body.append(e.el);
    expect(name().value).toBe('Importado X');
  });
});
