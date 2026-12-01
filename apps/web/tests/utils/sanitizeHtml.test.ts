import { describe, expect, it } from 'vitest';
import { sanitizeHtml } from '../../src/utils/sanitizeHtml';

describe('sanitizeHtml', () => {
  it('keeps an allowed sup tag with a class attribute', () => {
    expect(sanitizeHtml('<sup class="collection-isotope-mass">210</sup>Po')).toBe(
      '<sup class="collection-isotope-mass">210</sup>Po',
    );
  });

  it('keeps allowed b and br tags', () => {
    expect(sanitizeHtml('<b>Жирный</b> и <br>текст')).toBe('<b>Жирный</b> и <br>текст');
  });

  it('removes a script tag together with its content', () => {
    expect(sanitizeHtml('<script>alert(1)</script>После')).toBe('После');
  });

  it('removes an img tag with an event-handler attribute', () => {
    expect(sanitizeHtml('<img src=x onerror=alert(1)>text')).toBe('text');
  });

  it('strips attributes other than class from allowed tags', () => {
    expect(sanitizeHtml('<sup onclick="alert(1)">210</sup>')).toBe('<sup>210</sup>');
  });

  it('keeps the remaining allowlisted tags sub, strong, span, i and em', () => {
    expect(sanitizeHtml('<sub>3</sub>PO<sub>4</sub> и <strong>жирный</strong>, <span>обёртка</span>, <i>и</i> <em>эм</em>')).toBe(
      '<sub>3</sub>PO<sub>4</sub> и <strong>жирный</strong>, <span>обёртка</span>, <i>и</i> <em>эм</em>',
    );
  });

  it('unwraps tags that are not allowlisted, keeping their text', () => {
    expect(sanitizeHtml('<a href="javascript:alert(1)">x</a>')).toBe('x');
  });

  it('returns an empty string for an empty input', () => {
    expect(sanitizeHtml('')).toBe('');
  });

  it('returns an empty string for a whitespace-only input', () => {
    expect(sanitizeHtml('   ')).toBe('');
  });
});
