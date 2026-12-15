// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest';
import { HelpOverlay } from './help';
import { DEFAULT_KEYS } from './keys';

describe('HelpOverlay', () => {
  afterEach(() => document.body.replaceChildren());
  it('mostra a versão no rodapé', () => {
    new HelpOverlay(DEFAULT_KEYS, () => {}, '0.1.0-rc.1');
    expect(document.querySelector('.help-version')?.textContent).toBe('Glazeminal 0.1.0-rc.1');
  });
  it('sem versão, sem rodapé', () => {
    new HelpOverlay(DEFAULT_KEYS, () => {});
    expect(document.querySelector('.help-version')).toBeNull();
  });
});
