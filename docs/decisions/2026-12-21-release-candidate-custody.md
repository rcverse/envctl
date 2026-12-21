# Verify release files without uploading Actions artifacts

The release gates rebuild and compare the candidate, then pass the checksum manifest digest
between jobs. Linux rehearsals and draft preparation rebuild from the pinned commit and check
the resulting bytes against that digest. A GitHub draft is the owner’s review surface for the
candidate files, since uploads to Actions on the public repository would be downloadable before
release approval.
