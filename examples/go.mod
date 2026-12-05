module github.com/robotraconteur/robotraconteur_go/examples

go 1.27

require github.com/robotraconteur/robotraconteur_go v0.1.2

// Development module, not published with the bindings: builds against the
// repository's robotraconteur package.
replace github.com/robotraconteur/robotraconteur_go => ../
