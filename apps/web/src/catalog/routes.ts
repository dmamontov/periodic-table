export const catalogServicePath = '/api/catalog.v1.CatalogService';

export const catalogRoutes = {
  getCatalogVersion: {
    alias: '/api/catalog/version',
    procedure: `${catalogServicePath}/GetCatalogVersion`,
  },
  getCatalogSnapshot: {
    alias: '/api/catalog/snapshot',
    procedure: `${catalogServicePath}/GetCatalogSnapshot`,
  },
} as const;
