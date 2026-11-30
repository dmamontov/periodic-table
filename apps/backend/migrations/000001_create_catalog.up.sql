-- Atomic numbers, ordinals and media byte counts are bounded by the catalog format.
-- squawk-ignore-file prefer-bigint-over-int
BEGIN;

SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TYPE catalog_localized_text AS (
    "plain" text,
    "ru" text,
    "en" text,
    "zh" text
);

CREATE TYPE catalog_partial_date AS (
    "exact" text,
    "from" text,
    "to" text
);

CREATE TYPE catalog_color AS (
    "hex" text,
    "finish" text,
    "label" catalog_localized_text
);

CREATE TYPE catalog_overview AS (
    "latinName" text,
    "englishName" text,
    "discoveryYear" text,
    "casNumber" text,
    "discoveryCountry" text,
    "electronShellConfig" text,
    "electronCount" text,
    "protonCount" text,
    "neutronCount" text,
    "electronConfiguration" text,
    "discoverer" catalog_localized_text,
    "sampleColors" catalog_color[],
    "hasImage" boolean,
    "hasSpectre" boolean
);

CREATE TYPE catalog_properties AS (
    "atomicMass" text,
    "density" text,
    "meltingPoint" text,
    "boilingPoint" text,
    "valence" text,
    "group" text,
    "block" text,
    "aggregationState" text
);

CREATE TYPE catalog_thermal AS (
    "fusionHeat" text,
    "specificHeat" text,
    "thermalExpansion" text,
    "vaporizationHeat" text
);

CREATE TYPE catalog_atomic AS (
    "oxidationState" text,
    "ionCharge" text,
    "ionizationPotential" text,
    "atomicRadius" text,
    "covalentRadius" text,
    "vanDerWaalsRadius" text
);

CREATE TYPE catalog_electromagnetic AS (
    "electricalConductivity" text,
    "electricalType" text,
    "magneticType" text,
    "volumeMagneticSusceptibility" text,
    "massMagneticSusceptibility" text,
    "molarMagneticSusceptibility" text,
    "electricalResistivity" text,
    "superconductingTemperature" text
);

CREATE TYPE catalog_crystal AS (
    "structureCode" text,
    "gridParams" text,
    "axialRatio" text,
    "debyeTemperature" text,
    "spaceGroup" text,
    "spaceGroupNumber" text
);

CREATE TYPE catalog_material AS (
    "pubchemCid" text,
    "rtecsNumber" text,
    "brinellHardness" text,
    "mohsHardness" text,
    "vickersHardness" text,
    "bulkModulus" text,
    "youngModulus" text,
    "liquidDensity" text,
    "molarVolume" text,
    "poissonRatio" text,
    "shearModulus" text,
    "soundSpeed" text,
    "refractiveIndex" text,
    "thermalConductivity" text
);

CREATE TYPE catalog_reactivity AS (
    "electronegativity" text,
    "electronAffinity" text
);

CREATE TYPE catalog_nuclear AS (
    "halfLife" text,
    "lifetime" text,
    "neutronCrossSection" text,
    "nfpaCube" text
);

CREATE TYPE catalog_prevalence AS (
    "universe" text,
    "sun" text,
    "ocean" text,
    "humanBody" text,
    "crust" text,
    "meteorites" text
);

CREATE TYPE catalog_nuclide AS (
    "isotope" text,
    "slug" text
);

CREATE TYPE catalog_isotope_group AS (
    "decay" text
);

CREATE TYPE catalog_element_base AS (
    "mass" text,
    "oldGroup" text,
    "group" smallint,
    "row" smallint,
    "col" smallint,
    "periodEnd" boolean
);

CREATE TYPE catalog_element_detail AS (
    "youtube" text,
    "overview" catalog_overview,
    "description" catalog_localized_text,
    "applications" catalog_localized_text,
    "properties" catalog_properties,
    "thermo" catalog_thermal,
    "atomic" catalog_atomic,
    "electromagnetic" catalog_electromagnetic,
    "grid" catalog_crystal,
    "additional" catalog_material,
    "reactivity" catalog_reactivity,
    "nucleus" catalog_nuclear,
    "prevalence" catalog_prevalence,
    "ghs" text[],
    "radiacodeIsotope" catalog_nuclide,
    "isotopes" catalog_isotope_group,
    "productionNote" catalog_localized_text
);

CREATE TYPE catalog_decay_parent AS (
    "symbol" text,
    "isotope" text,
    "sampleState" text
);

CREATE TYPE catalog_annotation AS (
    "label" text,
    "energy" numeric
);

CREATE TYPE catalog_purity AS (
    "value" numeric,
    "approx" boolean
);

CREATE TYPE catalog_weight AS (
    "mg" numeric,
    "approx" boolean
);

CREATE TYPE catalog_physical AS (
    "sampleState" text,
    "container" text,
    "acquiredDate" text,
    "description" catalog_localized_text,
    "allotrope" catalog_localized_text,
    "purity" catalog_purity,
    "weight" catalog_weight,
    "manufactureDate" catalog_partial_date
);

CREATE TYPE catalog_radioactive AS (
    "isotope" text,
    "sourceType" text,
    "decayParent" catalog_decay_parent[]
);

CREATE TYPE catalog_spectrum AS (
    "filename" catalog_localized_text,
    "annotations" catalog_annotation[],
    "leadShielded" boolean,
    "note" catalog_localized_text
);

CREATE TYPE catalog_sample AS (
    "reason" text,
    "physical" catalog_physical,
    "radioactive" catalog_radioactive,
    "spectrum" catalog_spectrum,
    "retained" boolean
);

CREATE TYPE catalog_wishlist_candidate AS (
    "isotope" text,
    "sampleState" text,
    "container" text,
    "link" text,
    "status" text,
    "description" catalog_localized_text,
    "decayParent" catalog_decay_parent[]
);

CREATE TABLE catalog_versions (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{64}$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE TABLE active_catalog (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    version_id text NOT NULL REFERENCES catalog_versions(id)
);

CREATE TABLE elements (
    version_id text NOT NULL REFERENCES catalog_versions(id) ON DELETE CASCADE,
    atomic_number integer NOT NULL CHECK (atomic_number BETWEEN 1 AND 118),
    symbol text NOT NULL CHECK (symbol ~ '^[A-Z][a-z]?$'),
    base_data catalog_element_base NOT NULL,
    detail_data catalog_element_detail NOT NULL,
    wire_shape text[] NOT NULL,
    PRIMARY KEY (version_id, symbol),
    UNIQUE (version_id, atomic_number)
);

CREATE TABLE element_translations (
    version_id text NOT NULL,
    symbol text NOT NULL,
    locale text NOT NULL CHECK (locale IN ('ru', 'en', 'zh')),
    name text NOT NULL,
    PRIMARY KEY (version_id, symbol, locale),
    FOREIGN KEY (version_id, symbol) REFERENCES elements(version_id, symbol)
);

CREATE TABLE element_isotopes (
    version_id text NOT NULL,
    symbol text NOT NULL,
    position integer NOT NULL CHECK (position > 0),
    mass integer NOT NULL CHECK (mass > 0),
    abundance text,
    PRIMARY KEY (version_id, symbol, position),
    UNIQUE (version_id, symbol, mass),
    FOREIGN KEY (version_id, symbol) REFERENCES elements(version_id, symbol)
);

CREATE TABLE production_countries (
    version_id text NOT NULL,
    symbol text NOT NULL,
    position integer NOT NULL CHECK (position > 0),
    country text NOT NULL CHECK (country ~ '^[a-z]{2}$'),
    share text,
    PRIMARY KEY (version_id, symbol, position),
    UNIQUE (version_id, symbol, country),
    FOREIGN KEY (version_id, symbol) REFERENCES elements(version_id, symbol)
);

CREATE TABLE media_objects (
    sha256 text PRIMARY KEY CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    bytes integer NOT NULL CHECK (bytes > 0),
    content_type text NOT NULL
);

CREATE TABLE catalog_media (
    version_id text NOT NULL REFERENCES catalog_versions(id),
    kind integer NOT NULL CHECK (kind BETWEEN 1 AND 4),
    logical_id text NOT NULL,
    sha256 text NOT NULL REFERENCES media_objects(sha256),
    PRIMARY KEY (version_id, kind, logical_id)
);
CREATE INDEX catalog_media_hash ON catalog_media(sha256);

CREATE TABLE collection_samples (
    version_id text NOT NULL,
    symbol text NOT NULL,
    role text NOT NULL CHECK (role IN ('current', 'history', 'alternate')),
    position integer NOT NULL CHECK (position >= 0),
    -- Kind 4 identifies a gamma spectrum in catalog_media.
    spectrum_media_kind integer NOT NULL DEFAULT 4,
    spectrum_id text,
    background_id text,
    sample_data catalog_sample NOT NULL,
    wire_shape text[] NOT NULL,
    PRIMARY KEY (version_id, symbol, role, position),
    CONSTRAINT collection_samples_spectrum_media_kind_check CHECK (spectrum_media_kind = 4),
    CONSTRAINT collection_samples_role_position_check CHECK ((role = 'current') = (position = 0)),
    FOREIGN KEY (version_id, symbol) REFERENCES elements (version_id, symbol),
    CONSTRAINT collection_samples_spectrum_media_fkey
        FOREIGN KEY (version_id, spectrum_media_kind, spectrum_id)
        REFERENCES catalog_media (version_id, kind, logical_id),
    CONSTRAINT collection_samples_background_media_fkey
        FOREIGN KEY (version_id, spectrum_media_kind, background_id)
        REFERENCES catalog_media (version_id, kind, logical_id)
);

CREATE TABLE catalog_wishlists (
    version_id text NOT NULL,
    symbol text NOT NULL,
    wire_shape text[] NOT NULL,
    PRIMARY KEY (version_id, symbol),
    FOREIGN KEY (version_id, symbol) REFERENCES elements (version_id, symbol)
);

CREATE TABLE wishlist_entries (
    version_id text NOT NULL,
    symbol text NOT NULL,
    position integer NOT NULL CHECK (position > 0),
    candidate_data catalog_wishlist_candidate NOT NULL,
    PRIMARY KEY (version_id, symbol, position),
    CONSTRAINT wishlist_entries_wishlist_fkey
        FOREIGN KEY (version_id, symbol) REFERENCES catalog_wishlists (version_id, symbol)
);

COMMIT;
