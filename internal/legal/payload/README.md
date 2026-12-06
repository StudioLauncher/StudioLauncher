The build workflow writes `THIRD_PARTY_NOTICES.txt` into this folder with
`tools/notices` and builds the launcher with the build tag `notices`. The
file lists the license texts of all third-party code linked into the build
for its platform. It is not committed; builds without it contain no
notices.
