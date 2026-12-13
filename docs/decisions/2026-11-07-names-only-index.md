# Names-only index

The Keychain provides storage but not suitable service enumeration, so envctl keeps a local `names`
index containing one sorted credential name per line. The format deliberately carries no values or
policy flags; delivery-policy encoding is deferred until that feature exists and before real data
accumulates. Atomic replacement and cross-process locking protect the index because shell startup
and concurrent writes depend on a complete, stable name set.
