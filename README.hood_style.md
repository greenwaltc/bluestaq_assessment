# Team Notes, or Who Told Bob He Could Write on That?

Alice keeps a grocery list. Bob's allowed to read it. His crew, Team Red, is allowed to write on it. Long as Bob runs with Red, he can put “family-size barbecue chips” on there with his whole chest. Take him off Red and he can still *read* “family-size barbecue chips.” My man just lost the pen mid-snack.

That's Team Notes. It runs on your own machine. One Go program answers requests over a private connection called HTTPS. SQLite keeps the plain-text notes tucked away on disk. Every fresh note starts with an audience of one. The owner decides who gets eyes on it (**viewer**), who gets a pen (**editor**), and when the whole slip goes in the shredder for good. You can get invited by name or through a crew. Best invite you *still have* wins. Flash yesterday's pass all you like, Robert. We check the list today.

## Open up shop

### What you gotta bring

Open a terminal in the folder you just cloned. Look for `Taskfile.yml` and the little program named `task` that you can run. If you can't see either, check the address on the porch.

Mac or Linux works, including Linux under WSL on Windows. Your machine can be x86-64 or ARM64. The starter uses Bash, the regular shell tools, `tar`, either `curl` or `wget` to fetch things, and either `shasum` or `sha256sum` to check what came in the bag. Bring internet the first time. The starter picks up Mise, Task, Go, and the Go packages for you. SQLite rides inside the service. Ain't nobody gotta find it a parking spot.

### First window keeps the lights on

```sh
./task dev:cold-start
```

First time through, it fetches the exact tool versions, builds the app, makes a local certificate for the secure connection, and puts the demo folks and their teams on the books. Wait till the log says `service.listening`. **Leave this window running.** That's the homie behind the counter. You send him home, you gon' be standing there ordering chips from a dark building.

### Second window knocks on the door

Open another terminal in that same folder. Hit this exactly.

```sh
curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz
```

You want `{"status":"ok"}`. That's shop talk for “I'm up.” The file after `--cacert` tells curl how to recognize the seal your machine just made. Somebody already posted up on port 8080? Start the service with `NOTES_ADDR=127.0.0.1:8081 ./task dev:cold-start` and switch 8080 to 8081 in both the knock above and Postman below.

### Let Postman play everybody in the argument

1. Open the Postman **desktop** app. Go to **Settings → Certificates → CA Certificates** and add `.local/team-notes/tls/ca.pem` from this project. Leave SSL certificate verification on. Now Postman recognizes the shop too.
2. Hit **Import** and pick the collection linked here. Its `baseUrl` is the shop address, `https://127.0.0.1:8080`. If you moved doors, change that last number. [Team Notes collection](postman/team-notes.postman_collection.json)
3. Start with a freshly stocked database. Hit **Run collection** and let the requests go in order. **01 · Start here** hands out short-lived demo passes. **02 · Notes and sharing** makes a note and walks Alice, Bob, team boss Casey, and outsider Devon up to the counter. Watch the test results. Some folks are *supposed* to get turned away. Bob heard “put the pen down” and the check went green? Beautiful. Security workin'. Bob sulkin'.

The counter only takes calls from your own machine. The local pass desk lets you play the folks on the demo roster. **Ctrl+C** in the first window closes shop. Run `./task dev:run` to open back up. Notes, invites, team lineups, and the files for your secure connection stay in `.local/team-notes/`. Everybody needs a fresh pass after a restart. The collection handles that errand.

## For whoever came to grade the joint

### Follow one slip from cradle to shredder

Start with the table of who can do what and compare it to the menu of requests. Then follow “make it,” “edit it,” and “trash it” from the front door to the code handling the slip. A whole-slip edit needs **both title and body**. Only the owner gets to put that slip through the shredder. [House rules](PRD.md#access-rules) · [Request menu](openapi.yaml) · [Front door](cmd/notes/main.go) · [Folks handling the slips](cmd/notes/notes.go)

### Catch Bob tryna borrow that pen again

Watch folder **02**. Bob writes through Team Red, loses his spot, then slides the *very same pass* across the counter for another edit. `403`. “You can look. Put my pen back.” Pull his last personal invite too and the note disappears from his list. Ask for it by number and he gets `404`, same answer he'd get for a slip that never existed. Devon in the back learnin' absolutely nobody's business. [Who can touch the note](cmd/notes/notes.go) · [Who got invited](cmd/notes/sharing.go) · [Who's on the team](cmd/notes/members.go)

### Close up for real, then count the merch

1. Run **03 · Prepare restart fixture** on its own. Turn on **Keep variable values** so Postman remembers which slips to ask about.
2. Stop the service with **Ctrl+C**. Bring it back with `./task dev:run` using the same data folder.
3. Run **04 · Verify restart and clean up**. The saved note and its invites should still be there. Bob should still be short one pen. The deleted note should still be gone-gone.

A whole-collection run does 03 and 04 back-to-back. For proof the place remembers overnight, you gotta actually turn the lights off between 'em.

### Check the books

```sh
./task dev:test
./bin/mise exec -- go vet ./...
```

First one runs the Ginkgo/Gomega tests. Second one gets Go to look the code over for trouble. Then peek at how SQLite lines folks up to make changes one at a time. Think about Alice taking back the pen right as Bob tries to write. Taking turns keeps the order straight. Now picture a line round the block and reckon how long the last homie waits. [How the line works](cmd/notes/database.go) · [Why we picked it](project_context/decisions/0004-sqlite-and-note-authorization.md)

Want a clean run for the grader without Bob trackin' chip dust through your own notes? Pick a **new** data folder. Here's an example.

```sh
NOTES_DATA_DIR=.local/reviewer ./task dev:cold-start
```

That shop starts with the expected lineup. Trust its own `.local/reviewer/tls/ca.pem` in Postman and use that path after `--cacert` in curl. When it's time to reopen, use `NOTES_DATA_DIR=.local/reviewer ./task dev:run`. Same shop, same books. Bob's personnel drama stays on his side of town.
