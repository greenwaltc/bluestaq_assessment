# Team Notes presents *Ain't Nobody Tell Bob to Get the Big Bag*

> **BOB**　“On everything I love, Alice put me in charge of provisions.”
>
> **ALICE**　“I texted you ‘bring ice.’”
>
> **BOB**　“Provisions.”

Welcome to the cookout. Alice got a list on her laptop. Only she can see it till she lets somebody look. She lets Bob *read* it. She lets Team Red *write* on it. Bob's on Red, so by half past two, right under “one bag ice,” somebody done wrote “one family-size barbecue chips, for management.”

Bob is management in the sense that he manages to be there when the food come out.

## Pull up a chair and run it

Get in the project folder on your Mac or Linux machine. Linux on Windows works too. You see `Taskfile.yml` and `task`? That's the spot. Get online the first time so the thing can fetch its own groceries. Open a terminal and paste this.

```sh
./task dev:cold-start
```

Wait for `service.listening`. **Leave that window open.** That's the kitchen. Open a *second* terminal in the same folder and holler through the little window.

```sh
curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz
```

If it hollers back `{"status":"ok"}`, y'all in business. Only your machine can holler through here. If 8080's taken, start up with `NOTES_ADDR=127.0.0.1:8081 ./task dev:cold-start` and use 8081 in that long line and in Postman.

## Get Postman to reenact the incident

Postman plays all four parts on your machine. Alice owns the list. Casey runs Red. Bob brought a pen from home. Devon came over 'cause he heard yelling.

1. Open Postman on your desktop. Under **Settings → Certificates → CA Certificates**, add `.local/team-notes/tls/ca.pem`. That's how Postman recognizes your kitchen. Leave SSL verification on.
2. Hit **Import** and pick the [Team Notes collection](postman/team-notes.postman_collection.json). Its `baseUrl` already says `https://127.0.0.1:8080`. If you moved to 8081, change it here too.
3. On a fresh setup, hit **Run collection** and let it play in order. **01 · Start here** hands out passes. **02 · Notes and sharing** is where Bob's afternoon takes a turn.

> **CASEY**　“Bob, you off Red.”
>
> **BOB**　“Cool. Lemme just put down a lil' French onion dip right quick.”
>
> **COUNTER**　`403`.
>
> **BOB**　“Check my pass, fam. Same picture. Same handsome individual.”
>
> **ALICE**　“We know it's you. That's how come we know to take the pen.”

Bob can still read. Alice gave him that much *personally*. Then she takes back that invite too. Now the note's gone from his list. He asks for it by number. `404`. Same answer as if he'd made the number up. A green check on that scene means the brush-off went exactly right.

> **DEVON**　“What was on the list, though?”
>
> **COUNTER**　`404`.
>
> **DEVON**　“Damn. I ain't even in the story like that.”

## See if the kitchen remembers a face

Run **03 · Prepare restart fixture** by itself with **Keep variable values** on. Now hit **Ctrl+C** in the first terminal. Whole joint closed. Chairs upside down on the tables.

Open it back up with `./task dev:run`, using the same data folder. Run **04 · Verify restart and clean up**. The saved slip's still there. The invites still say what Alice said. Bob's still down a pen, and the slip that got thrown away stays gone. Postman gets fresh passes. The books stay in `.local/team-notes/`. Running 03 and 04 straight through skips the best part. You gotta close the kitchen between 'em to see what it remembers.

**Grader want their own cookout?** Start with a new folder using `NOTES_DATA_DIR=.local/reviewer ./task dev:cold-start`. Give Postman and curl the seal at `.local/reviewer/tls/ca.pem`. Reopen with `NOTES_DATA_DIR=.local/reviewer ./task dev:run`. That way Bob's appeal gets heard at a whole separate folding table.

## Receipts, since somebody's cousin “know computers”

- **Who said Alice runs this?** Follow one slip getting made, changed, then chucked. To replace it, turn in both the title and the words underneath. Only its owner gets to trash it for good. [The agreement](PRD.md#access-rules) · [The menu](openapi.yaml) · [Where requests come in](cmd/notes/main.go) · [What happens to the slip](cmd/notes/notes.go)
- **Who took my man's pen?** Look up Bob's best invite *right now*. Let Casey change the lineup, then look again. [Who can touch a slip](cmd/notes/notes.go) · [Alice's invites](cmd/notes/sharing.go) · [Casey's lineup](cmd/notes/members.go)
- **This whole operation legit?** Run `./task dev:test` and `./bin/mise exec -- go vet ./...`. The bookkeeper lets one change through at a time. Easy to tell whose turn it was. Might be a minute if everybody pull up at once. [The bookkeeper](cmd/notes/database.go) · [Why we hired 'em](project_context/decisions/0004-sqlite-and-note-authorization.md)

> **ALICE**　“While you was appealin' all this, where the ice at?”
>
> *Bob looks down at one family-size bag of barbecue chips.*
>
> **BOB**　“I may have misunderstood the scope of my office.”
