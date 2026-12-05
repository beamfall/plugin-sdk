## ADDED Requirements

### Requirement: Beamfall clients own every rendered template

Beamfall SHALL provide and test the cross-client surface templates and primitives. A plugin SHALL
only select a host-known template by stable ID and compatible version range and bind declarative
content to its typed named slots. A plugin package SHALL NOT contain HTML, JavaScript, CSS, SwiftUI,
Compose, downloaded view bytecode or another client-executed UI implementation.

#### Scenario: Package attempts to supply client UI code

- **WHEN** a plugin package includes a client-rendered implementation instead of a known template
  reference and declarative slot bindings
- **THEN** admission fails and no client evaluates or renders that payload

### Requirement: Template compatibility is explicit and fail-closed

Each templated surface SHALL name a template ID, an inclusive compatible template-version range and
an optional host-known fallback surface. A host SHALL render only a template version it implements
within that range. If no compatible version exists, the host SHALL use the declared compatible
fallback; otherwise it SHALL omit an optional surface or reject a required surface with a named
compatibility diagnostic. It SHALL NOT reinterpret unknown templates, slots or versions.

#### Scenario: Client does not implement the requested template version

- **WHEN** a plugin requests a template range unsupported by a client and declares a compatible
  fallback
- **THEN** the client renders the fallback without guessing at the unknown template

### Requirement: Slot bindings are typed and bounded

A host template SHALL publish typed named slots. A plugin binding SHALL name one slot and may supply
only the slot's declared data-source type, localized copy, artwork slot/card style, allowed theme
tokens, visibility rule, ordering, filter/sort choices or host-rendered action references. Unknown
bindings and values outside the template's closed vocabularies SHALL fail validation.

#### Scenario: Plugin binds a source to the wrong slot type

- **WHEN** a plugin binds a media feed to a slot that accepts localized copy only
- **THEN** validation fails before the surface reaches a client

### Requirement: Actions remain host-rendered and server-performed

A surface action binding SHALL reference a validated host-rendered Action Descriptor. The client
SHALL choose the native control, confirmation and accessibility behavior, and Core SHALL perform the
action subject to its declared risk and permissions. A binding SHALL NOT carry an executable event
handler, script or network request.

#### Scenario: Plugin exposes a destructive action

- **WHEN** a surface references a high-risk Action Descriptor
- **THEN** the host renders its native confirmation flow and invokes only the server descriptor
  after authorization

### Requirement: Hosts enforce cross-client quality budgets

Every template version SHALL define responsive behavior, semantic accessibility requirements and
bounded content/performance budgets, including slot cardinality, text/artwork bounds and expensive
effect policy. Plugins may choose only declared options; they SHALL NOT provide custom breakpoints,
focus order, animation code or unbounded collections. Hosts MAY reduce effects or content within
the declared semantics to maintain accessibility and smooth operation on constrained devices.

#### Scenario: Device cannot sustain an optional effect

- **WHEN** a supported template effect would exceed the device's performance budget
- **THEN** the host disables or substitutes that effect without changing the plugin's data meaning

### Requirement: Overrides layer safely after plugin defaults

Plugin declarations SHALL provide defaults and the finite set of allowed visibility, ordering,
filter, sort, card-style and theme-token choices. Operator overrides SHALL layer after plugin
defaults, and profile overrides SHALL layer after operator choices where policy permits. Every
override SHALL remain inside the plugin's allowed choices and the template contract; host safety,
accessibility and performance policy MAY only reduce or substitute presentation authority.

#### Scenario: Profile selects a different allowed sort

- **WHEN** a plugin allows title and recently-added sorts, defaults to title and the profile chooses
  recently-added
- **THEN** the host renders recently-added without mutating the signed plugin declaration

### Requirement: Child surfaces cannot replace the Beamfall shell

A child module MAY fill only a typed surface slot explicitly exposed by its selected parent release.
It SHALL satisfy the parent slot's interface/version and authority ceilings and SHALL NOT replace or
overlay global navigation, accounts, profiles, settings, consent, authorization, update or recovery
surfaces. A child SHALL NOT add further child slots.

#### Scenario: Child requests a global shell slot

- **WHEN** a child binds a surface outside the slots declared by its parent
- **THEN** planning or surface validation fails without activating the child

### Requirement: Existing LayoutSpec remains compatible

The template contract SHALL be additive. Bundles that declare only the existing `LayoutSpec` and
`SectionSpec` fields SHALL retain their current compiled-primitive behavior. A future SDK slice MAY
add optional template references and typed slot bindings or a parallel surface declaration, but it
SHALL NOT reinterpret existing fields. Legacy clients SHALL continue to use the existing layout;
template-aware clients SHALL use new declarations only after explicit compatibility negotiation.

#### Scenario: Existing plugin has no template reference

- **WHEN** a released bundle contains only its current LayoutSpec declarations
- **THEN** old and new hosts preserve the existing layout behavior
