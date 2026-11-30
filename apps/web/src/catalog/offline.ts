import { fromBinary, toBinary } from '@bufbuild/protobuf';
import { openDB, type DBSchema } from 'idb';
import {
  GetCatalogSnapshotResponseSchema,
  MediaKind,
  type GetCatalogSnapshotResponse,
  type Media,
} from '../gen/catalog/v1/catalog_pb';
import { mediaUrl } from './current';
import { catalogClient, downloadMedia } from './network';

export const MEDIA_CACHE = 'periodic-table-published-media-v1';
const STORE = 'snapshots';
const COMPLETE = 'complete';

interface CatalogDB extends DBSchema {
  snapshots: {
    key: string;
    value: Uint8Array;
  };
}

function openCatalogStore() {
  return openDB<CatalogDB>('periodic-table-catalog-v1', 1, {
    upgrade(database) {
      database.createObjectStore(STORE);
    },
  });
}

export async function readOfflineCatalog(): Promise<GetCatalogSnapshotResponse | null> {
  const database = await openCatalogStore();
  try {
    const bytes = await database.get(STORE, COMPLETE);
    return bytes ? fromBinary(GetCatalogSnapshotResponseSchema, bytes) : null;
  } finally {
    database.close();
  }
}

async function writeOfflineCatalog(snapshot: GetCatalogSnapshotResponse): Promise<void> {
  const database = await openCatalogStore();
  try {
    await database.put(STORE, toBinary(GetCatalogSnapshotResponseSchema, snapshot), COMPLETE);
  } finally {
    database.close();
  }
}

async function downloadVerified(cache: Cache, file: Media): Promise<void> {
  const url = mediaUrl(file.sha256);
  if (await cache.match(url)) return;

  const response = await downloadMedia(url);
  if (!response.ok) throw new Error(`Media download failed (${response.status})`);
  const bytes = await response.clone().arrayBuffer();
  if (bytes.byteLength !== file.size) throw new Error('Unexpected media size');
  const checksum = new Uint8Array(await crypto.subtle.digest('SHA-256', bytes));
  const hash = Array.from(checksum, (byte) => byte.toString(16).padStart(2, '0')).join('');
  if (hash !== file.sha256) throw new Error('Unexpected media checksum');
  await cache.put(url, response);
}

async function complete(snapshot: GetCatalogSnapshotResponse): Promise<void> {
  const cache = await caches.open(MEDIA_CACHE);
  const publishedMedia = snapshot.media.filter((file) => file.kind !== MediaKind.CRYSTAL_GRID);
  const unique = [...new Map(publishedMedia.map((file) => [file.sha256, file])).values()];
  for (let index = 0; index < unique.length; index += 6) {
    await Promise.all(unique.slice(index, index + 6).map((file) => downloadVerified(cache, file)));
  }
  await writeOfflineCatalog(snapshot);
}

export async function fetchCatalog(version: string): Promise<GetCatalogSnapshotResponse> {
  const snapshot = await catalogClient().getCatalogSnapshot({ version });
  if (snapshot.version !== version || snapshot.elements.length !== 118) throw new Error('Incomplete catalog snapshot');
  return snapshot;
}

export async function synchronizeCatalog(initial?: GetCatalogSnapshotResponse): Promise<void> {
  const sync = async () => {
    const { version } = await catalogClient().getCatalogVersion({});
    const offline = await readOfflineCatalog();
    const snapshot =
      [offline, initial].find((candidate) => candidate?.version === version) ?? (await fetchCatalog(version));
    await complete(snapshot);
  };
  if (navigator.locks) {
    await navigator.locks.request(MEDIA_CACHE, sync);
  } else {
    await sync();
  }
}
