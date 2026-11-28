# Guest mode

Guest mode lets a visitor use their own OBS setup on a computer that belongs to someone else, for example a guest speaker in a studio.

## Starting a guest session

1. Click **Guest**.
2. Choose **Import my profile…** to load an exported `.slprofile` file (with the key from the phone, if it is encrypted), or **Start with an empty profile**.
3. A banner shows that guest mode is active. Launch profiles, OBS settings and assets of the guest live in a temporary space; the owner's profiles are neither visible nor changed.
4. Start OBS as usual.

## Ending a guest session

When OBS is closed, StudioLauncher asks what should happen with the guest's data:

| Choice | Effect |
|---|---|
| **Export, then remove** | Writes an export of the current state (to take changes home), then deletes the guest space |
| **Remove my data** | Deletes the guest space immediately |
| **Continue in guest mode** | Keeps the data for another OBS start |

**End guest mode** in the banner offers the same choices at any time.

If a guest session ends without clean-up (for example after a power failure), StudioLauncher offers to remove the remaining guest data at its next start.

## What is removed

The guest space contains the OBS configuration, the scene collections, the assets and the private data and cache folders used by OBS during the session. On Linux the folder `~/.var/app/com.obsproject.Studio` is removed as well if it did not exist before the session. Downloaded plugins and OBS versions are shared with the owner and remain installed; they contain no personal data. See the [security page](../security.md) for limitations.
