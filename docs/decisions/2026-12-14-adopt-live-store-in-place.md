# Adopt the live store in place at cutover

The Go version replaced the owner's zsh envctl by reading the same Keychain service and names file,
with no value copied or re-entered; the zsh backup was a safety net, not the migration route. Its
first write converts the names file to a versioned format the zsh tool cannot read, so the way back
restores a pre-switch copy of that file together with the `PATH` link. Importing an archive stays a
separate recovery route, because copying every value through an archive adds handling of real values
and turns every zsh record export-visible.
