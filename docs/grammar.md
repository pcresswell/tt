# Team Topology DSL Grammar

This document defines the grammar for `.tt` (Team Topology) files.

## Syntax Overview

```
# This is a comment

# Team declarations
stream-aligned "Checkout Team"
platform "Payment Platform"
enabling "DevEx Team"
complicated-subsystem "Fraud Detection Engine"

# Interactions (how teams work together)
"Checkout Team" -> "Payment Platform" : x-as-a-service
"DevEx Team" -> "Checkout Team" : facilitating
"Checkout Team" -> "Order Team" : collaboration

# Dependencies (what teams depend on)
"Checkout Team" --> "Inventory Service"
"Checkout Team" --> "User Service" : auth
```

## Grammar (EBNF)

```ebnf
diagram         = { statement } ;
statement       = team_decl | interaction | dependency | comment | newline ;

team_decl       = team_type string ;
team_type       = "stream-aligned" | "platform" | "enabling" | "complicated-subsystem" ;

interaction     = string "->" string ":" interaction_mode ;
interaction_mode = "collaboration" | "x-as-a-service" | "facilitating" ;

dependency      = string "-->" string [ ":" string ] ;

comment         = "#" { any_char } newline ;
string          = '"' { char } '"' ;
newline         = "\n" ;
```

## Team Types

| Keyword | Description |
|---------|-------------|
| `stream-aligned` | Teams aligned to a flow of work from a segment of the business domain |
| `platform` | Teams that provide internal services to reduce cognitive load |
| `enabling` | Teams that help other teams adopt new capabilities |
| `complicated-subsystem` | Teams responsible for subsystems requiring specialist knowledge |

## Interaction Modes

| Keyword | Description | Visual Style |
|---------|-------------|--------------|
| `collaboration` | Two teams working closely together | Thick bidirectional line |
| `x-as-a-service` | One team consuming a service from another | Thin arrow |
| `facilitating` | One team helping another learn/adopt | Dashed line |

## Dependencies

Dependencies represent technical or organizational dependencies between teams.
They are shown as dashed arrows with an optional label.

```
"Team A" --> "Team B"           # Simple dependency
"Team A" --> "Team B" : api     # Labeled dependency
```

## Comments

Single-line comments start with `#`:

```
# This is a comment
stream-aligned "My Team"  # Inline comments are NOT supported
```

## Example

```tt
# E-commerce Platform Team Topology

# Platform teams
platform "Payment Gateway"
platform "Identity Platform"

# Stream-aligned teams
stream-aligned "Checkout"
stream-aligned "Search"
stream-aligned "Recommendations"

# Enabling team
enabling "Platform Engineering"

# Complicated subsystem
complicated-subsystem "ML Pipeline"

# Interactions
"Checkout" -> "Payment Gateway" : x-as-a-service
"Checkout" -> "Identity Platform" : x-as-a-service
"Search" -> "Identity Platform" : x-as-a-service
"Recommendations" -> "ML Pipeline" : x-as-a-service
"Platform Engineering" -> "Checkout" : facilitating
"Platform Engineering" -> "Search" : facilitating
"Search" -> "Recommendations" : collaboration

# Dependencies
"Recommendations" --> "ML Pipeline" : model-serving
```
