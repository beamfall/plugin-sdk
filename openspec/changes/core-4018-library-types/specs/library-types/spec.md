## ADDED Requirements

### Requirement: A plugin declares its library types

A `Bundle` SHALL be able to declare up to eight `LibraryTypes`. Each SHALL carry a unique slug id, a
display name and a description in the same locales, each description at most 120 characters, an
icon from `LibraryIcons()`, a group of `local` or `remote`, an optional family scope that names a
declared `FamilyScopes` value, and a setup. `ValidateBundle` SHALL refuse a declaration that breaks
any of these rules.

#### Scenario: Feed and provider types declared

- **WHEN** a bundle declares a `feed` type with one folder and a url-list, and a `provider` type
  with no folders and secret url fields
- **THEN** bundle validation accepts it

#### Scenario: Unknown icon refused

- **WHEN** a library type names an icon outside `LibraryIcons()`
- **THEN** bundle validation fails

### Requirement: Setup kinds and folder bounds are closed

A setup SHALL name a kind of `folder`, `feed` or `provider` and folder bounds where a maximum of 0
means unbounded and `{0,0}` means no folder field. A `folder` kind SHALL need at least one folder.

#### Scenario: Folder kind without folders

- **WHEN** a `folder` setup declares folder bounds `{0,0}`
- **THEN** bundle validation fails

### Requirement: Setup fields use a closed vocabulary

Each setup field SHALL use one of `text`, `url`, `url-list`, `text-list`, `select`, `toggle`,
`secret` or `header-list`, with a unique slug name and a label. Options SHALL appear only on a
select, patterns only on text fields, item limits only on lists, and an importer search only on a
url-list naming a declared importer. Secret fields SHALL carry no default.

#### Scenario: Search names an undeclared importer

- **WHEN** a url-list field's search names an importer the bundle does not declare
- **THEN** bundle validation fails

### Requirement: Field visibility depends on an earlier choice

A field's visibility condition SHALL name an earlier select or toggle field and a value that field
accepts. Input for a field whose condition does not hold SHALL be refused.

#### Scenario: Condition names a later field

- **WHEN** a field's visibility condition names a field declared after it
- **THEN** bundle validation fails

### Requirement: Plugins without declarations get a folder type

`EffectiveLibraryTypes` SHALL return the declared types, or for a bundle that declares none one
`folder` type with id `library`, the plugin's display name and default icon, group `local` and at
least one folder.

#### Scenario: Legacy plugin

- **WHEN** a bundle declares no library types
- **THEN** `EffectiveLibraryTypes` returns one folder type with id `library`

### Requirement: Setup input is validated without echoing values

`ValidateLibrarySetupInput` SHALL check folder bounds, unknown, duplicate and hidden fields,
required fields, value shapes, http or https URLs, patterns, lengths, item counts, header names and
option membership, and SHALL return refusals keyed by field, item index and code. Neither the
refusals nor `LibrarySetupInput`'s `fmt`, `GoString` or `slog` output SHALL contain a value.

#### Scenario: Secret in a refused URL

- **WHEN** a secret playlist URL with a non-http scheme is refused
- **THEN** the error names the field and `invalid-url` and does not contain the URL

### Requirement: Optional setup hooks

The SDK SHALL publish `LibrarySetupValidator`, which receives the full input before anything is
stored and returns refusals, and `LibrarySetupApplier`, which receives the Library id and only the
non-secret input once the Library exists and reports refused values without failing the Library.
Hosts SHALL discover both by type assertion.

#### Scenario: Applier sees no secrets

- **WHEN** a host calls an applier for a provider type
- **THEN** the input it passes is `NonSecret`, without secret field values
