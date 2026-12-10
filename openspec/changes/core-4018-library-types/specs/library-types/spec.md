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
accepts. Visibility SHALL be resolved in declaration order, so a field whose controller is hidden
is hidden too. Any submitted input for a hidden field, even an empty one, SHALL be refused.

#### Scenario: Condition names a later field

- **WHEN** a field's visibility condition names a field declared after it
- **THEN** bundle validation fails

#### Scenario: Controller hidden by its own condition

- **WHEN** toggle B depends on hidden toggle A and required field C depends on B's default
- **THEN** omitting B and C is accepted

### Requirement: Plugins without declarations get a folder type

`EffectiveLibraryTypes` SHALL return the declared types, or for a bundle that declares none one
`folder` type with id `library`, the plugin's display name and default icon, group `local` and at
least one folder.

#### Scenario: Legacy plugin

- **WHEN** a bundle declares no library types
- **THEN** `EffectiveLibraryTypes` returns one folder type with id `library`

### Requirement: Setup input is validated without echoing values

`ValidateLibrarySetupInput` SHALL check folder bounds, unknown, duplicate and hidden fields,
required fields, value shapes, http or https URLs with a hostname, patterns, lengths, item counts,
header names and values, and option membership. It SHALL return refusals keyed by field, item
index and a closed code, with no free text and never a value.

#### Scenario: Secret in a refused URL

- **WHEN** a secret playlist URL with a non-http scheme is refused
- **THEN** the error names the field and `invalid-url` and does not contain the URL

### Requirement: Unknown field names are not echoed

An undeclared field SHALL be refused as `unknown` by its position in the input, never by its
submitted name, which may be a misplaced secret.

#### Scenario: Secret submitted under an unknown name

- **WHEN** a value is submitted under a name the spec does not declare
- **THEN** the refusal reads `unknown[i]: unknown-field` and does not contain that name

### Requirement: Setup input redacts itself

The `fmt`, `GoString`, `slog` and JSON output of `LibrarySetupInput`, `LibrarySetupValue` and
`LibrarySetupHeader` SHALL contain no value, no submitted field name and no header name.

#### Scenario: Input nested in a logged request

- **WHEN** a struct holding the input is logged through a JSON slog handler
- **THEN** the log line contains no value

### Requirement: Optional setup hooks

The SDK SHALL publish `LibrarySetupValidator`, which receives the full input before anything is
stored and returns refusals, and `LibrarySetupApplier`, which receives the Library id and only the
non-secret input once the Library exists and reports refused values without failing the Library.
Hosts SHALL discover both by type assertion.

#### Scenario: Applier sees no secrets

- **WHEN** a host calls an applier for a provider type
- **THEN** the input it passes is `NonSecret`, without secret field values

### Requirement: Hook refusals are sanitized

Hook refusals are plugin-controlled strings, so hosts SHALL pass them through
`SanitizeLibrarySetupRefusals`, which maps an undeclared field to `unknown`, a code outside the
closed vocabulary to `rejected`, and an index below -1 to -1.

#### Scenario: Plugin returns an upstream error as a code

- **WHEN** a validator hook returns a refusal whose code embeds a URL
- **THEN** the sanitized refusal's code is `rejected`
