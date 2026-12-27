// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/posimo/Cluster.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package posimo

// Cluster is the root cluster of a text diagram. The index of a block
// is its uid. CucaDiagramTxtMaker uses no subclusters.
type Cluster []Block
