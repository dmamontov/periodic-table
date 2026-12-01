import { describe, expect, it } from 'vitest';
import { ref } from 'vue';
import { withSetup } from '../helpers/withSetup';
import { useCyclicPager } from '../../src/hooks/useCyclicPager';

describe('useCyclicPager', () => {
  it('disables canNavigate for count 0 and 1, enables for 2+', () => {
    const [, wrapper] = withSetup(() => {
      const zero = useCyclicPager(ref(0));
      const one = useCyclicPager(ref(1));
      const two = useCyclicPager(ref(2));
      expect(zero.canNavigate.value).toBe(false);
      expect(one.canNavigate.value).toBe(false);
      expect(two.canNavigate.value).toBe(true);
    });
    wrapper.unmount();
  });

  it('initializes index to the given initial value', () => {
    const [pager, wrapper] = withSetup(() => useCyclicPager(ref(3), 2));
    expect(pager.index.value).toBe(2);
    wrapper.unmount();
  });

  it('defaults initial index to 0', () => {
    const [pager, wrapper] = withSetup(() => useCyclicPager(ref(3)));
    expect(pager.index.value).toBe(0);
    wrapper.unmount();
  });

  it('navigate(1)/navigate(-1) wrap around cyclically', () => {
    const [pager, wrapper] = withSetup(() => useCyclicPager(ref(3)));
    pager.navigate(-1);
    expect(pager.index.value).toBe(2);
    pager.navigate(1);
    expect(pager.index.value).toBe(0);
    pager.navigate(1);
    expect(pager.index.value).toBe(1);
    pager.navigate(5);
    expect(pager.index.value).toBe(0);
    wrapper.unmount();
  });

  it('navigate is a no-op when count <= 1', () => {
    for (const count of [0, 1]) {
      const [pager, wrapper] = withSetup(() => useCyclicPager(ref(count), 0));
      pager.navigate(1);
      expect(pager.index.value).toBe(0);
      pager.navigate(-1);
      expect(pager.index.value).toBe(0);
      wrapper.unmount();
    }
  });

  it('reacts to count changes and re-enables navigation', () => {
    const count = ref(1);
    const [pager, wrapper] = withSetup(() => useCyclicPager(count));
    expect(pager.canNavigate.value).toBe(false);
    count.value = 3;
    expect(pager.canNavigate.value).toBe(true);
    pager.navigate(1);
    expect(pager.index.value).toBe(1);
    wrapper.unmount();
  });

  it('goTo sets index unconditionally without clamping', () => {
    const [pager, wrapper] = withSetup(() => useCyclicPager(ref(3), 0));
    pager.goTo(2);
    expect(pager.index.value).toBe(2);
    pager.goTo(5);
    expect(pager.index.value).toBe(5);
    pager.goTo(-1);
    expect(pager.index.value).toBe(-1);
    wrapper.unmount();
  });
});
