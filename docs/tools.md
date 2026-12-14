# Tools

## Overseerr

| Tool | What it does |
|---|---|
| `overseerr_request_title` | Search by name and request the best match in one step. Takes `title`, optional `year`, `media_type` (`movie` or `tv`), `seasons`, `is_4k`. |
| `overseerr_search` | Search and show whether each result is already requested or available. |
| `overseerr_request_by_id` | Request a specific TMDB id (used after an ambiguous title). |
| `overseerr_list_requests` | Recent requests and status. Filter: `all`, `pending`, `approved`, `available`, `processing`. |

How `overseerr_request_title` decides:

1. One exact title match (and year, if given): request it.
2. Several exact matches (remakes), or no exact match among several results: request nothing and return candidates (`needs_choice`). The assistant should ask you or retry with a `year`.
3. Already available or already requested: skip and say so.
4. TV with no `seasons`: all seasons.

With Plex sign-in the request is made as you; with an API key it is made as the admin. If Overseerr needs admin approval for your account, the response says the request is waiting for approval.

## Plex

| Tool | What it does |
|---|---|
| `plex_libraries` | List libraries. |
| `plex_search` | Find titles in a library. |
| `plex_collections` | List collections, or the titles inside one. |
| `plex_add_to_collection` | Add titles (by name) to a collection; creates it if missing. Titles not found or ambiguous are reported in `not_found` and skipped. |
| `plex_remove_from_collection` | Remove titles from a collection (they stay in the library). |

Collections are regular, not smart, collections. Titles must already be in Plex, so request them in Overseerr first and add them once they arrive.

## Sonarr and Radarr

`sonarr_list`, `sonarr_queue`, `sonarr_search` and the same three for `radarr_`. List shows the library, queue shows active downloads with progress and errors, search tells the app to look for releases of an item already in its library.

## Example prompts

- "Add Dune (2021) and Arrival to Overseerr."
- "What's waiting for approval in Overseerr?"
- "Is anything stuck in the Radarr queue?"
- "Put every Alien movie in a Plex collection called Xenomorph."
