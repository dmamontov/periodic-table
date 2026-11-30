import { createHash, webcrypto } from 'node:crypto';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { create } from '@bufbuild/protobuf';
import { IDBFactory } from 'fake-indexeddb';
import 'fake-indexeddb/auto';
import {
  GetCatalogSnapshotResponseSchema,
  MediaKind,
  type GetCatalogSnapshotResponse,
} from '../../src/gen/catalog/v1/catalog_pb';
import { fetchCatalog, MEDIA_CACHE, readOfflineCatalog, synchronizeCatalog } from '../../src/catalog/offline';

const network = vi.hoisted(() => ({
  getCatalogVersion: vi.fn<() => Promise<{ version: string }>>(),
  getCatalogSnapshot: vi.fn<(request: { version: string }) => Promise<GetCatalogSnapshotResponse>>(),
  downloadMedia: vi.fn<(url: string) => Promise<Response>>(),
}));

vi.mock('../../src/catalog/network', () => ({
  catalogClient: () => network,
  downloadMedia: network.downloadMedia,
}));

function image(content: string) {
  return {
    kind: MediaKind.ELEMENT_IMAGE,
    sha256: createHash('sha256').update(content).digest('hex'),
    logicalId: content,
    size: content.length,
  };
}

function snapshot(version: string, media: ReturnType<typeof image>[] = []): GetCatalogSnapshotResponse {
  return create(GetCatalogSnapshotResponseSchema, {
    version,
    elements: Array.from({ length: 118 }, (_, index) => ({ number: index + 1 })),
    media,
  });
}

beforeEach(() => {
  vi.resetAllMocks();
  vi.stubGlobal('indexedDB', new IDBFactory());
  vi.stubGlobal('crypto', webcrypto);
  vi.stubGlobal('navigator', {});
  const entries = new Map<string, Response>();
  const cache = {
    match: (url: string) => entries.get(url)?.clone(),
    put: (url: string, response: Response) => entries.set(url, response.clone()),
  };
  vi.stubGlobal('caches', {
    open: (name: string) => {
      expect(name).toBe(MEDIA_CACHE);
      return cache;
    },
  });
});

afterEach(() => vi.unstubAllGlobals());

describe('offline catalog synchronization', () => {
  it('downloads each unique file once and reads back a complete snapshot', async () => {
    const sample = image('test');
    const first = snapshot('first', [sample, sample]);
    expect(await readOfflineCatalog()).toBeNull();
    network.getCatalogVersion.mockResolvedValue({ version: first.version });
    network.downloadMedia.mockResolvedValue(new Response('test'));

    await synchronizeCatalog(first);
    expect(network.getCatalogSnapshot).not.toHaveBeenCalled();
    await synchronizeCatalog();
    expect(network.downloadMedia).toHaveBeenCalledExactlyOnceWith('/media/' + sample.sha256);
    expect(await readOfflineCatalog()).toEqual(first);
  });

  it('uses packaged images instead of downloading grids from an older catalog', async () => {
    const grid = { ...image('legacy grid'), kind: MediaKind.CRYSTAL_GRID };
    const old = snapshot('legacy', [grid]);
    network.getCatalogVersion.mockResolvedValue({ version: old.version });

    await synchronizeCatalog(old);

    expect(network.downloadMedia).not.toHaveBeenCalled();
    expect(await readOfflineCatalog()).toEqual(old);
  });

  it('serializes sync across tabs when Web Locks are available', async () => {
    const request = vi.fn(async (_key: string, run: () => Promise<void>) => run());
    vi.stubGlobal('navigator', { locks: { request } });
    network.getCatalogVersion.mockResolvedValue({ version: 'new' });
    network.getCatalogSnapshot.mockResolvedValue(snapshot('new'));
    await synchronizeCatalog();
    expect(request).toHaveBeenCalledExactlyOnceWith(MEDIA_CACHE, expect.any(Function));
    expect((await readOfflineCatalog())?.version).toBe('new');
  });

  it.each([
    [new Response('busy', { status: 503 }), 'Media download failed'],
    [new Response('bad'), 'Unexpected media size'],
    [new Response('fail'), 'Unexpected media checksum'],
  ])('keeps the previous version if a required file fails validation', async (response, error) => {
    network.getCatalogVersion.mockResolvedValueOnce({ version: 'old' }).mockResolvedValue({ version: 'new' });
    const old = snapshot('old');
    await synchronizeCatalog(old);

    network.getCatalogSnapshot.mockResolvedValue(snapshot('new', [image('test')]));
    network.downloadMedia.mockResolvedValue(response);
    await expect(synchronizeCatalog()).rejects.toThrow(error);
    expect(await readOfflineCatalog()).toEqual(old);
  });

  it('rejects missing and wrong versions before making files active', async () => {
    network.getCatalogSnapshot
      .mockResolvedValueOnce(snapshot('old'))
      .mockResolvedValueOnce(create(GetCatalogSnapshotResponseSchema, { version: 'new' }));
    await expect(fetchCatalog('new')).rejects.toThrow('Incomplete catalog snapshot');
    await expect(fetchCatalog('new')).rejects.toThrow('Incomplete catalog snapshot');
  });
});
