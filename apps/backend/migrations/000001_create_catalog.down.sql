-- This rollback removes the tables and types created by the initial migration.
-- squawk-ignore-file ban-drop-table, ban-drop-type
BEGIN;

SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

DROP TABLE wishlist_entries;
DROP TABLE catalog_wishlists;
DROP TABLE collection_samples;
DROP TABLE catalog_media;
DROP TABLE media_objects;
DROP TABLE production_countries;
DROP TABLE element_isotopes;
DROP TABLE element_translations;
DROP TABLE elements;
DROP TABLE active_catalog;
DROP TABLE catalog_versions;

DROP TYPE catalog_wishlist_candidate;
DROP TYPE catalog_sample;
DROP TYPE catalog_spectrum;
DROP TYPE catalog_radioactive;
DROP TYPE catalog_physical;
DROP TYPE catalog_weight;
DROP TYPE catalog_purity;
DROP TYPE catalog_annotation;
DROP TYPE catalog_decay_parent;
DROP TYPE catalog_element_detail;
DROP TYPE catalog_element_base;
DROP TYPE catalog_isotope_group;
DROP TYPE catalog_nuclide;
DROP TYPE catalog_prevalence;
DROP TYPE catalog_nuclear;
DROP TYPE catalog_reactivity;
DROP TYPE catalog_material;
DROP TYPE catalog_crystal;
DROP TYPE catalog_electromagnetic;
DROP TYPE catalog_atomic;
DROP TYPE catalog_thermal;
DROP TYPE catalog_properties;
DROP TYPE catalog_overview;
DROP TYPE catalog_color;
DROP TYPE catalog_partial_date;
DROP TYPE catalog_localized_text;

COMMIT;
