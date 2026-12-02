import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import { describe, expect, it, vi } from 'vitest';

const script = readFileSync('public/pwa-standalone-init.js', 'utf8');

interface OrientationStub {
  matches: boolean;
  changeListeners: (() => void)[];
}

const createOrientationStub = (matches: boolean): OrientationStub => {
  const changeListeners: (() => void)[] = [];
  return { matches, changeListeners };
};

const stubWithListeners = (stub: OrientationStub, mode: 'addEventListener' | 'addListener' | 'none') => {
  if (mode === 'none') {
    return {
      get matches() {
        return stub.matches;
      },
    };
  }
  if (mode === 'addListener') {
    return {
      get matches() {
        return stub.matches;
      },
      addListener: (listener: () => void) => stub.changeListeners.push(listener),
    };
  }
  return {
    get matches() {
      return stub.matches;
    },
    addEventListener: (type: string, listener: () => void) => {
      if (type === 'change') stub.changeListeners.push(listener);
    },
  };
};

const runScript = (options: {
  standalone?: boolean;
  displayMode?: boolean;
  orientation: OrientationStub;
  listenerMode?: 'addEventListener' | 'addListener' | 'none';
  metaContent?: string | null;
}) => {
  const add = vi.fn();
  const meta = { content: options.metaContent ?? 'width=device-width, initial-scale=1' };
  const querySelector = vi.fn(() => (options.metaContent === null ? null : meta));
  const orientationQuery = stubWithListeners(options.orientation, options.listenerMode ?? 'addEventListener');
  const windowAddEventListener = vi.fn();

  runInNewContext(script, {
    document: { documentElement: { classList: { add } }, querySelector },
    window: {
      matchMedia: vi.fn((query: string) =>
        query === '(orientation: landscape)'
          ? orientationQuery
          : { matches: options.displayMode ?? !!options.standalone },
      ),
      addEventListener: windowAddEventListener,
      navigator: { standalone: options.standalone },
    },
  });

  return { add, meta, querySelector, windowAddEventListener };
};

const fireChange = (orientation: OrientationStub) => {
  orientation.changeListeners.forEach((listener) => listener());
};

describe('standalone mode before Vue mounts', () => {
  it.each([
    { displayMode: true, standalone: undefined, expected: true },
    { displayMode: false, standalone: true, expected: true },
    { displayMode: false, standalone: undefined, expected: false },
  ])('handles display mode $displayMode and iOS standalone $standalone', ({ displayMode, standalone, expected }) => {
    const add = vi.fn();
    const matchMedia = vi.fn(() => ({ matches: displayMode }));

    runInNewContext(script, {
      document: { documentElement: { classList: { add } } },
      window: { matchMedia, navigator: { standalone } },
    });

    expect(matchMedia).toHaveBeenCalledWith('(display-mode: standalone)');
    expect(add.mock.calls).toEqual(expected ? [['pwa-standalone']] : []);
  });
});

describe('viewport meta mutation', () => {
  const loadWithMeta = (navigatorValue: Record<string, unknown>) => {
    const add = vi.fn();
    const meta = { content: 'width=device-width, initial-scale=1' };
    const querySelector = vi.fn(() => meta);
    const orientationStub = createOrientationStub(false);
    const orientationQuery = stubWithListeners(orientationStub, 'addEventListener');

    runInNewContext(script, {
      document: { documentElement: { classList: { add } }, querySelector },
      window: {
        matchMedia: vi.fn((query: string) =>
          query === '(orientation: landscape)' ? orientationQuery : { matches: true },
        ),
        addEventListener: vi.fn(),
        navigator: navigatorValue,
      },
    });

    return { add, meta, querySelector };
  };

  it('leaves the meta untouched on ios standalone in portrait', () => {
    const env = loadWithMeta({ standalone: true });
    expect(env.add).toHaveBeenCalledWith('pwa-standalone');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1');
  });

  it('appends the scaling keys on android-like standalone', () => {
    const env = loadWithMeta({});
    expect(env.querySelector).toHaveBeenCalledWith('meta[name="viewport"]');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, user-scalable=no, maximum-scale=1');
  });
});

describe('landscape viewport-fit cover', () => {
  it('adds viewport-fit=cover in landscape', () => {
    const env = runScript({ standalone: true, orientation: createOrientationStub(true) });
    expect(env.add).toHaveBeenCalledWith('pwa-standalone');
    expect(env.querySelector).toHaveBeenCalledWith('meta[name="viewport"]');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, viewport-fit=cover');
    expect(env.windowAddEventListener).toHaveBeenCalledWith('orientationchange', expect.any(Function), false);
    expect(env.windowAddEventListener).toHaveBeenCalledWith('resize', expect.any(Function), false);
  });

  it('keeps the meta without viewport-fit in portrait', () => {
    const env = runScript({ standalone: true, orientation: createOrientationStub(false) });
    expect(env.meta.content).not.toContain('viewport-fit');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1');
  });

  it('toggles viewport-fit when orientation changes', () => {
    const orientation = createOrientationStub(false);
    const env = runScript({ standalone: true, orientation });

    orientation.matches = true;
    fireChange(orientation);
    expect(env.meta.content).toContain('viewport-fit=cover');

    orientation.matches = false;
    fireChange(orientation);
    expect(env.meta.content).not.toContain('viewport-fit');

    orientation.matches = true;
    fireChange(orientation);
    fireChange(orientation);
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, viewport-fit=cover');
  });

  it('registers the change listener via addListener fallback', () => {
    const orientation = createOrientationStub(false);
    const env = runScript({ standalone: true, orientation, listenerMode: 'addListener' });

    orientation.matches = true;
    fireChange(orientation);
    expect(env.meta.content).toContain('viewport-fit=cover');
  });

  it('applies the initial state without any change listener support', () => {
    const env = runScript({ standalone: true, orientation: createOrientationStub(true), listenerMode: 'none' });
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, viewport-fit=cover');
  });

  it('skips the cover toggle when the meta is missing', () => {
    const env = runScript({ standalone: true, orientation: createOrientationStub(true), metaContent: null });
    expect(env.add).toHaveBeenCalledWith('pwa-standalone');
  });

  it('composes the android scaling keys with the landscape cover toggle', () => {
    const orientation = createOrientationStub(false);
    const env = runScript({
      displayMode: true,
      orientation,
      metaContent: 'width=device-width, initial-scale=1.0',
    });

    expect(env.meta.content).toBe('width=device-width, initial-scale=1.0, user-scalable=no, maximum-scale=1');

    orientation.matches = true;
    fireChange(orientation);
    expect(env.meta.content).toBe(
      'width=device-width, initial-scale=1.0, user-scalable=no, maximum-scale=1, viewport-fit=cover',
    );

    orientation.matches = false;
    fireChange(orientation);
    expect(env.meta.content).toBe('width=device-width, initial-scale=1.0, user-scalable=no, maximum-scale=1');
  });
});
