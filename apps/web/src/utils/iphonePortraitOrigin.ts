export function trackIphonePortraitOrigin(): void {
  const portrait = window.matchMedia('(orientation: portrait)');
  const viewport = window.visualViewport;
  const root = document.documentElement;
  const style = root.style;
  let reservedTop = 0;
  let frame = 0;
  let settleUntil = 0;

  function measure(settled: boolean): void {
    const top = Math.max(0, -document.body.getBoundingClientRect().top);
    if (root.hasAttribute('data-portrait-return')) {
      const inset = parseFloat(getComputedStyle(root).getPropertyValue('--pwa-return-inset')) || 0;
      reservedTop = Math.max(reservedTop, inset);
      if (settled || (reservedTop > 0 && top >= reservedTop)) {
        root.removeAttribute('data-portrait-return');
        reservedTop = 0;
      }
    }
    style.setProperty('--pwa-portrait-origin', Math.max(top, reservedTop) + 'px');
  }

  function sample(now: number): void {
    frame = 0;
    if (!portrait.matches) return;
    measure(now >= settleUntil);
    if (now < settleUntil) frame = window.requestAnimationFrame(sample);
  }

  function refresh(): void {
    if (!portrait.matches) {
      root.setAttribute('data-portrait-return', '');
      reservedTop = 0;
      style.removeProperty('--pwa-portrait-origin');
      return;
    }
    measure(false);
    settleUntil = performance.now() + 600;
    if (!frame) frame = window.requestAnimationFrame(sample);
  }

  portrait.addEventListener('change', refresh);
  window.addEventListener('pageshow', refresh);
  window.addEventListener('orientationchange', refresh);
  window.addEventListener('resize', refresh);
  window.addEventListener('scroll', refresh);
  viewport?.addEventListener('resize', refresh);
  viewport?.addEventListener('scroll', refresh);
  refresh();
}
