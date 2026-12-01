gomion's release CLI (E-2347) orders a set of Go modules, found across repos, into release levels. A module's level is 0 when it requires no other module in the set, and otherwise one more than the highest level among the set's modules it requires. Each level is released only after every lower level is published. Today gomion has `gompkg.ModuleSet.OrderModules`, a flat topological sort, and E-2608 moves module discovery (`FindNestedModules`) into go-goutil.

Ordering modules by their requires is Go-module knowledge and not specific to gomion, so it belongs in go-goutil beside discovery, where gomion and other tools can use it.

Objective: go-goutil gains a function that takes a set of modules (module path, directory and requires, read from go.mod) and returns them grouped into levels, with only requires within the set counting and a cycle reported as an error that names the modules in it.

Success: test/ covers a single module, a chain, a diamond, requires outside the set being ignored, and a cycle; gomion's E-2347 calls it in place of OrderModules.
