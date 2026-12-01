import { afterEach, describe, expect, it } from 'vitest';
import { nextTick } from 'vue';
import DrawerShell from '../../../src/components/common/DrawerShell.vue';
import { mountComponent } from '../../helpers/mountComponent';

/** reka's portal teleports only after the component mounts, so body queries need one tick first. */
async function mountDrawer(options: Parameters<typeof mountComponent>[1] = {}) {
  const wrapper = mountComponent(DrawerShell, options);
  await nextTick();
  return wrapper;
}

/** Teleport-to-body content isn't reachable via wrapper.find(), and isn't cleaned up between tests without an explicit unmount. */
afterEach(() => {
  document.body.innerHTML = '';
});

describe('DrawerShell', () => {
  it('renders the backdrop/panel/slot content and marks the panel open when isOpen is true', async () => {
    await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer', panelClass: 'my-drawer' },
      slots: { default: '<p>Body</p>' },
    });

    const backdrop = document.body.querySelector('.drawer-shell__backdrop');
    expect(backdrop).not.toBeNull();
    expect(backdrop?.getAttribute('aria-label')).toBe('Close drawer');

    const panel = document.body.querySelector('.drawer-shell');
    expect(panel?.classList.contains('drawer-shell--open')).toBe(true);
    expect(panel?.classList.contains('my-drawer')).toBe(true);
    expect(panel?.getAttribute('aria-hidden')).toBe('false');
    expect(panel?.querySelector('p')?.textContent).toBe('Body');
  });

  it('hides the backdrop and marks the panel closed/aria-hidden when isOpen is false', async () => {
    await mountDrawer({
      props: { isOpen: false, closeLabel: 'Close drawer' },
    });

    expect(document.body.querySelector('.drawer-shell__backdrop')).toBeNull();
    const panel = document.body.querySelector('.drawer-shell');
    expect(panel?.classList.contains('drawer-shell--open')).toBe(false);
    expect(panel?.getAttribute('aria-hidden')).toBe('true');
  });

  it('exposes the panel as a non-modal dialog: role=dialog, no aria-modal, body scroll untouched', async () => {
    await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
    });

    const panel = document.body.querySelector('.drawer-shell');
    expect(panel?.getAttribute('role')).toBe('dialog');
    expect(panel?.hasAttribute('aria-modal')).toBe(false);
    expect(document.body.style.overflow).toBe('');
  });

  it('emits close when the backdrop is clicked', async () => {
    const wrapper = await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
    });

    const backdrop = document.body.querySelector<HTMLButtonElement>('.drawer-shell__backdrop');
    backdrop?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    await nextTick();

    expect(wrapper.emitted('close')).toHaveLength(1);
  });

  it('stays open on a pointerdown outside the panel (dismissal is the backdrop button only)', async () => {
    const wrapper = await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
    });
    await new Promise((r) => setTimeout(r, 0));

    document.body
      .querySelector('.drawer-shell__backdrop')
      ?.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }));
    await nextTick();

    expect(wrapper.emitted('close')).toBeUndefined();
    expect(document.body.querySelector('.drawer-shell__backdrop')).not.toBeNull();
  });

  it('emits close on Escape (reka dialog dismissal)', async () => {
    const wrapper = await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
    });

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));

    expect(wrapper.emitted('close')).toHaveLength(1);
  });

  it('does not emit close on other keys', async () => {
    const wrapper = await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
    });

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));

    expect(wrapper.emitted('close')).toBeUndefined();
  });

  it('moves focus into the panel on open and restores it to the opener on close', async () => {
    const wrapper = await mountDrawer({
      props: { isOpen: false, closeLabel: 'Close drawer' },
      slots: { default: '<button class="first-slot-button">First</button>' },
    });
    const opener = document.createElement('button');
    document.body.appendChild(opener);
    opener.focus();

    await wrapper.setProps({ isOpen: true });
    await new Promise((r) => setTimeout(r, 0));
    expect(document.activeElement).toBe(document.body.querySelector('.first-slot-button'));

    await wrapper.setProps({ isOpen: false });
    await new Promise((r) => setTimeout(r, 0));
    expect(document.activeElement).toBe(opener);
  });

  it('wraps Tab from the last focusable element back to the first', async () => {
    await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
      slots: {
        default: '<button class="first-slot-button">First</button><button class="last-slot-button">Last</button>',
      },
    });
    await new Promise((r) => setTimeout(r, 0));

    const last = document.body.querySelector<HTMLButtonElement>('.last-slot-button')!;
    last.focus();
    const event = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true });
    last.dispatchEvent(event);

    expect(event.defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(document.body.querySelector('.first-slot-button'));
  });

  it('wraps Shift+Tab from the first focusable element to the last', async () => {
    await mountDrawer({
      props: { isOpen: true, closeLabel: 'Close drawer' },
      slots: {
        default: '<button class="first-slot-button">First</button><button class="last-slot-button">Last</button>',
      },
    });
    await new Promise((r) => setTimeout(r, 0));

    const first = document.body.querySelector<HTMLButtonElement>('.first-slot-button')!;
    first.focus();
    const event = new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true });
    first.dispatchEvent(event);

    expect(event.defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(document.body.querySelector('.last-slot-button'));
  });
});
