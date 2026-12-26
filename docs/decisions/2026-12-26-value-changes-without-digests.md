# Note that a value changed, and keep no digest of it

To know that a backup holds an older value, envctl records the time at which it last saved a different value for each name. A digest of
each value would also catch changes made outside envctl, but anyone who reads the file could test guesses against it, which
matters for short passwords. A record that is damaged or wrong makes a backup look older, never newer.
