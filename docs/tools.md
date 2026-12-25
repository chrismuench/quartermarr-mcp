# Tools

## Overseerr

| Tool | What it does |
|---|---|
| `overseerr_request_title` | Search by name and request the best match in one step. Takes `title`, optional `year`, `media_type` (`movie` or `tv`), `seasons`, `is_4k`, `dry_run`. |
| `overseerr_search` | Search and show whether each result is already requested or available. |
| `overseerr_request_by_id` | Request a specific TMDB id (used after an ambiguous title). |
| `overseerr_discover` | Find titles by keyword, genre, rating, votes and year. Shows what is already requested or available. Keyword matching is loose, so the assistant reviews the list. |
| `overseerr_request_many` | Request up to 40 titles at once (title+year or TMDB id). Give `collection` and `library` to also queue them for a Plex collection. `dry_run` looks every title up and shows what would happen without requesting anything. |
| `overseerr_list_requests` | Recent requests and status (newest 20, up to 50 with `limit`). Filter: `all`, `pending`, `approved`, `available`, `processing`. Also returns `total`, so the assistant knows when there are more. |
| `overseerr_review_request` | Approve or decline a pending request by id. Needs an Overseerr user with the Manage Requests permission, or an API key. |

How `overseerr_request_title` decides:

1. One exact title match (and year, if given): request it.
2. Several exact matches (remakes), or no exact match among several results: request nothing and return candidates (`needs_choice`). The assistant should ask you or retry with a `year`.
3. Already available or already requested: skip and say so.
4. TV with no `seasons`: all seasons.
5. With `dry_run`: same lookup, but nothing is requested (`would_request`).

With Plex sign-in the request is made as you; with an API key it is made as the admin. If Overseerr needs admin approval for your account, the response says the request is waiting for approval.

## Plex

| Tool | What it does |
|---|---|
| `plex_libraries` | List libraries. |
| `plex_search` | Find titles in a library. |
| `plex_collections` | List collections, or the titles inside one. |
| `plex_add_to_collection` | Add titles (by name) to a collection; creates it if missing. Titles not found or ambiguous are reported in `not_found` and skipped. `dry_run` shows what would be added. |
| `plex_plan_collection` | Queue titles (by TMDB id) for a collection. Those in Plex are added now, the rest later. |
| `plex_sync_collections` | Check Plex now and add queued titles that have finished downloading. |
| `plex_collection_plans` | Show queued collections and which titles are still waiting. |
| `plex_remove_from_collection` | Remove titles from a collection (they stay in the library). `dry_run` shows what would be removed. |

Collections are regular, not smart, collections. Titles must already be in Plex, so request them in Overseerr first and add them once they arrive.

## Collections of titles you do not have yet

Plex can only put titles it already has into a collection, and a requested movie takes a while to download. So Quartermarr keeps a plan: the collection name and the TMDB ids that belong in it, saved in `plans.json` in its data folder. Titles already in Plex are added immediately. The rest are added automatically as each one appears in the library:

- In server mode (Docker or Unraid) it checks every 15 minutes (`QUARTERMARR_SYNC_MINUTES` changes this).
- When running locally over stdio it checks at start-up and whenever you call `plex_sync_collections`.

Each title is added once. If you later remove one from the collection by hand, it is not put back. Matching uses the TMDB id Plex stores for each title, which the current Plex Movie and TV agents provide.

Typical flow: ask for "highly rated Christmas comedies", the assistant calls `overseerr_discover`, drops the ones that do not fit, then calls `overseerr_request_many` with the chosen titles plus `collection: "Christmas Favorites"` and `library: "Movies"`.

## Sonarr and Radarr

`sonarr_list`, `sonarr_queue`, `sonarr_search` and the same three for `radarr_`. List shows the library (50 titles unless you give `limit`, plus `total` and `truncated` so the assistant can narrow with `filter`), queue shows active downloads with progress and errors, search tells the app to look for releases of an item already in its library.

## Example prompts

- "Add Dune (2021) and Arrival to Overseerr."
- "What's waiting for approval in Overseerr?"
- "Is anything stuck in the Radarr queue?"
- "Find highly rated Christmas comedies, request the good ones, and make a Plex collection of them."
- "Put every Alien movie in a Plex collection called Xenomorph."
