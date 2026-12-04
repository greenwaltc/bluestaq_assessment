# The Book of Receipts, or How Bob Lost Custody of a Grocery List

*A Team Notes spoof in nine sittings. Everybody got a story. Git kept the receipts.*

## 2026-12-03 · One button, big dawg

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Aight, peep game. My people need somewhere to scribble a note, read it, fix it, and chuck it when it's old news. We buildin' it in Go. I want the next homie to come through with a clean laptop, push *one button*, and be in business. Don't hand that man a socket wrench and three hours of homework.

Mise can fetch the tools. Put the big moves up top in the Taskfile and the little errands underneath. Go see how the folks over at `~/projects/discoveri` run they shop. Read their `AGENTS.md`. Bring home the house rules that fit us. Every time a little piece works on its own, save it in Git while it's still hot. Change the play, change the paperwork.

Get Ginkgo and Gomega to check the little pieces, the whole outfit, and whatever we swore we fixed last Tuesday. Set up Postman so the new kid can open it and see what to press. And write down what I said, what you said, which robot said it, and how hard its little forehead was wrinklin'. Somebody's grading us.

Today? Just get the motor to turn over. Ain't nobody asked you to upholster the seats.

**The bot, sleeves rolled up.** Discoveri's got a book of commands, a book of “why we did that,” and a little note for whoever takes the next shift. I can work with that. I'll leave the starter in the box. For now you knock, the service hollers “I'm up.” That'll give Postman somebody to talk to.

**The bot, later.** Four checks from Ginkgo, three from Postman. All good. Now lemme try it on a fresh copy with empty pockets. No Go, no Mise, no Task sittin' around quietly doin' me favors.

**The receipt.** Stand in the project's front room and hit this.

```sh
./task dev:cold-start
```

It fetches the gear and wakes the thing up. Knock on its door and it says `{"status":"ok"}`. That's its whole vocabulary. Ctrl+C puts it to bed. Tried the whole move from scratch on an Apple Silicon Mac. Intel Macs and Linux got their sizes written down, but ain't nobody tried the shoes on 'em yet. [Knock on the door](http://127.0.0.1:8080/healthz)

Wanna see the receipts yourself? Hit `./task dev:test`, or keep the thing awake, open the collection in Postman, and press **Run collection**. Each working piece got its own save in Git. Even this conversation got a paper trail. [Postman collection](postman/team-notes.postman_collection.json) · [Original receipts](AI_ASSISTED_DEV_RECORD.md)

## 2026-12-03 · The Great Empty Binder Caper

Model `gpt-6.2-sol` · Reasoning effort `xhigh`

**Me.** Cuz. When I said “bring the cookbook over,” what possessed you to come back with a three-ring binder and the smell of somebody else's chicken? I wanted the *recipes*. Get back over to Discoveri, bring the good pages, and season 'em for our kitchen. Silly goose. Who keeps sellin' you this juice?

**The bot.** Fair. I gave you the short version of the short version. Lemme bring over who does what, how we change a setting, who checks the work, what gets written down when the thing runs, and which chores kick off other chores. I'll use our actual Go starter, our address setting, and our Postman check in the examples.

**The bot, halfway out the door.** Pages are in. Finna check the links and see if them commands do what I said they do—

*Turn cut off right there. No final word from the goose.*

## 2026-12-03 · Right binder, wrong crib

Model `gpt-6.2-sol` · Reasoning effort `xhigh`

**Me.** Big dawg. Read me the address on that porch.

**The bot.** …

**Me.** Mmm-hmm. I took the other folder off your map. Take them docs to the *assessment*.

**The bot.** Found our spot. `~/projects/bluestaq_assessment`. Starter's here. Hookup to GitHub's here. Beautiful stack of freshly written instructions is, regrettably, across town.

**The receipt.** Brought the pages home and saved 'em in Git. Crew rules, code rules, how to read the logs, how to work the tools, where the next shift picks up, and why we set the place up like this. [House rules](AGENTS.md) · [Standards](standards/README.md) · [Why we did it that way](project_context/decisions/README.md)

Four Go checks passed, Postman hit all three, and `go vet` had no beef with the code. Told the service to answer at a different address and it did. Gave it a busted address and it stopped like it should. Hit Ctrl+C and it went home. Quite a day for a machine whose only line is “I'm up.” [Receipts](project_context/EVIDENCE.md)

## 2026-12-03 · First sit-down at the corner store

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Put the hammer down, fam. First we talk. Each round, tell me what you been assuming, ask me what you need to know, and remember what I already told you. If my idea got a hole, stick your finger through it. When I say we're straight, put the whole deal in `PRD.md` up front. That's our written agreement on what we're building.

Notes gotta survive somebody pullin' the plug. I know SQLite, PostgreSQL, and MySQL. Pick something light. Figure out who you are and whose stuff you can touch. Maybe the file cabinet itself needs a lock on each drawer? Hear me out on that. Keep the web side simple, keep a readable trail, and put our conversations in a sealed envelope called HTTPS. Homemade seal's fine for practice. Postman could use a little desk that hands out pretend ID cards. If we need a whole DMV, forget I said it.

Make the working pieces easy to swap. The little bundles just carryin' data can stay plain. We pass slips called JSON back and forth. Help me pick what people can ask for, and write a menu called OpenAPI that a regular person can click through. Live updates can take the day off. Follow the house rules.

**The bot.** Checked the house book. One shop, one machine? SQLite. It's a file. Give it a shelf that survives clean-up and see if both the note *and the guest list* stay put when the lights come back. It takes one writer at a time. If we open a chain of stores, or need the cabinet to enforce them locks itself, we talk again. Go already knows how to answer the door, seal the envelope, and write down what happened in labeled boxes. Postman can learn our local seal and still check it every time. [SQLite's take](https://www.sqlite.org/whentouse.html) · [Go's door service](https://pkg.go.dev/net/http) · [Go's logbook](https://pkg.go.dev/log/slog)

Give Bob a signed pass with a time limit. The pass says “this is Bob.” We still look at today's list to see what Bob can touch. As for the code, I hear you on swappin' out the parts that do work. Can everybody point to one shared logbook and one shared hookup to the cabinet?

**The bot pulls up a milk crate.** Say Alice writes “bring ice” on a slip. Five things, then I'll let you get back to your chips.

1. Does Bob get to read that just 'cause he runs with Alice? Or does she gotta invite him? For the demo she could let him read, catch him tryin' to edit, then take the invite back.
2. Alice leaves the crew. Whose slip is it now?
3. Is “viewer” allowed to look, “editor” allowed to write, and Alice the only one who can pass it around or tear it up?
4. Can the person at the counter check each slip every time, even when handing out a list? Or does the cabinet gotta stop 'em if they mess up? For that second one I'd look at PostgreSQL.
5. Title and a few lines enough? If Alice and Bob both scribble on an old copy, does the last one to the counter win, or we makin' 'em settle it in the parking lot?

## 2026-12-03 · Bob claims he knows the owner

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Skip the DMV. And yeah, everybody use the same logbook and the same hookup. I ain't walkin' round changing sixteen clocks 'cause the one on the stove is fast.

Keep a real list of teams and who's on 'em. Alice owns her slip. Bob says “I know Alice.” Congratulations, Robert. We all know Alice. She still gotta give you the nod. She can give one person or a whole crew readin' rights or writin' rights. Only she can share it or trash it. One owner per slip.

Let the counter check every order. Nobody gets a peek in the wrong bag. Title and plain words'll do it. Last allowed save sticks. If Bob gets there last, whatever fool thing Bob wrote is what we got. Next round. House rules.

**The bot.** Got you. I'll write that in the book. Bob shows his pass every trip, and I check the list right then. Blue gets an invite, a new Blue member gets in, a departing one loses Blue's invite. If Alice leaves, she takes her ownership with her. The app sets up our shared gear once. Our own working parts just gotta know how to do the job they signed up for.

**The bot moves the chips off the paperwork.**

1. Blue can write. Bob's personal invite says he can read. I figure he can write through Blue, even if Alice takes his personal invite back. Or does she need a special “everybody except this dude” button?
2. Can Alice invite anybody we know, or only her teammates? If she invites Bob personally and then he leaves their last crew together, is that invite still good?
3. Whoever puts Bob on Blue just handed him every slip shared with Blue. Shall we stock the demo with ready-made folks and teams? Who can make a team or change its lineup?
4. Alice sees each slip she owns or can read once. Some nosy cat guesses the number on a private slip, we give 'em the same “can't find it” we give for thin air. That's `404`. Bob can see it but tries to write on it? “Put the pen down.” That's `403`. We good?
5. Can Alice see the guest list, change a name from reader to writer in one move, or cross it off? Stamp “reader” twice and it's still one invite. Bob sees his own deal. Does he need to be all up in everybody else's?

## 2026-12-03 · Several crews, one Bob

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** You got it. Folks can run with more than one crew. One slip can go to several crews. Best invite you've still got wins. Alice ain't gotta invent a whole punishment button for Bob personally, tempting as the man makes it.

She can share straight to anybody we know. Bob keeps his own invite even if his whole crew gets cut off. Start with a ready-made lineup. Give each team at least one boss who can change who's on it. Yeah on the rest. Next round, playa. House rules.

**The bot.** Picture this. Bob can read on his own. Blue lets him read. Red lets him write. My man shows up with three invites to the same cookout and wants three plates. He gets *one* slip on his list, and he can write on it. Soon as he leaves Red, he's down to readin'. Postman can walk that whole little tragedy.

Being Blue's boss means you can change Blue's lineup. If Alice gave Blue readin' rights, the boss reads along with everybody else. Alice holds the eraser and the guest list. She can turn the whole team's access up, down, or off. Anybody with a better invite somewhere else keeps it.

**The bot counts on one hand.**

1. We hand out the starting names, teams, and bosses. Bosses can add and drop regulars we already know. The lineup sticks overnight. Do the starting bosses stay put? If bosses can boot bosses, somebody better stop the last one from quittin' and takin' the keys.
2. Can Alice invite any crew in town, or does she gotta belong? Whoever runs that crew can bring new folks around later.
3. Alice sees the guest list. Bob sees “you can edit.” Is that enough business for Bob?
4. `POST /notes` makes a slip. `PUT /notes/{id}` hands in a whole replacement. Gotta put something you can see in the title. Rest can be blank. Alice changes “bring ice” to “bring two bags.” Bob hands in yesterday's copy with a new line down the bottom. Boom, it's “bring ice” again. We livin' with that, or we want a little patch job called `PATCH` that leaves the bits he didn't send alone?
5. Alice hits `DELETE /notes/{id}`. Slip goes, invites go, she gets `204` for “handled.” Anybody asking after it gets `404`, Alice included. Gone-gone?

## 2026-12-03 · Who got ice after Alice left?

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Starting bosses stay bosses. They can't crown nobody, snatch another boss's crown, or put one out on the curb. Alice gotta be on a team to invite it. Everybody gets just enough power to handle their own business. Run with that whole-slip save. Gone means *gone*-gone. You reckon we ready to write this thing? Check the house book.

**The bot.** Read the receipts. One loose end. Alice gives Blue the slip while she's in Blue. Then she leaves Blue. Next Friday they open the cooler. Is the ice list still there?

My vote? Yeah. Blue keeps the invite. Alice still owns the slip, can see what she gave 'em, turn it down, or take it clean away. If she wants to turn it *up*, or invite 'em back after cutting 'em off, she gotta rejoin. Means even a kid who joins Blue next week can read it. You cool with that?

Three more things for the book. First time we open the store, we stock the lineup once. If the boss kicks Bob out on Monday, unplugging the register Tuesday ain't a resurrection ceremony. Bob's personal invites still stand. Second, that little ID desk is for the local demo. Postman gets signed passes for the people on our test list. Every trip, the service checks the pass and today's permissions. Put that in the menu for the grader.

Third, give the grader the Bob special. Let him write through Blue. Take him off Blue. Same pass, same Bob, same pen, next edit gets `403`. His personal read invite still works. Alice pulls that too. Slip disappears from his list. Bob comes back with the slip number he memorized. `404`. This man coulda bought the ice by now.

Say the word and I'll put the moves, the rights, and how we prove 'em in `PRD.md`.

## 2026-12-03 · Put it in writing before Bob appeals

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Bet. All of that. Write the whole deal up like we talked about.

**The bot.** At the assessment address. I checked the porch this time. I'll go round by round and make sure the menu, the guest rules, and the stories we promised the grader all line up.

**The receipt.** Wrote the PRD and saved it in Git. It's got the four note moves, the team lineup, who gets the pen, what survives a shutdown, how the sealed connection and signed passes work, and what Postman and OpenAPI owe the grader. Blue keeps its invite when Alice leaves. Pull Bob's rights and his old pass won't sweet-talk nobody. Restart the joint and the rules still stick. Where we hadn't picked the exact address or the little names on a form, I penciled in suggestions. [The written deal](PRD.md)

Meanwhile the actual machine, asked for comment, said “I'm up.”

## 2026-12-03 · Leave directions for the homie on the next shift

Model `gpt-6.2-astra` · Reasoning effort `high`

**Me.** Mane, make that OpenAPI menu official. Then write a proper walk-through for Sol, our next robot, with its thinking knob turned to Extra High. Give it places to stop, say what it did, and tell tomorrow's Sol where to pick back up. You ever walked into the kitchen with purpose and stood there holdin' a spoon, wonderin' who sent you? That's what we tryna prevent. House rules.

**The bot.** Checked the deal and the house book. I'll give each stop a way to prove the work's done. Menu checker took the file. Postman swallowed all twelve orders without burpin'. Now I'm matching the guide to those same twelve names and leaving room to say what's half-cooked.

**The receipt.** Twelve moves on the menu, twelve requests made it through Postman's door. Wrote down the demo lineup, what's on the slip when you ask for a pass, and where the local file lives that tells your machine to trust our seal. Builder and grader can order off the same menu. [OpenAPI menu](openapi.yaml) · [Sol's walk-through](project_plan/implementation-guide.md)

Seven stops in the guide. All seven still ahead of us. At each one Sol writes what got done, where it got saved or which edits are still loose, what passed, and the very next move. Fresh shift starts at **Checkpoint 1: Local HTTPS**. Coming back mid-shift? Find the first stop marked active and pick up the spoon.

The starter passed its Go checks and `go vet`. The full note business still gotta earn its stripes by passing those stories as Sol builds it. Bob folded the twelve-item menu into his pocket and asked the machine if his order was ready.

“I'm up,” said the machine.
