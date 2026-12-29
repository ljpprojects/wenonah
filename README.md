# Wenonah

Wenonah is a basic Git remote built in Go. It is designed for you (and others
who you give access) to push changes, and for anyone to pull them. Obviously
you self host a server, don't trust me with your secrets, no less a big
centralised server! What's that? This code is on one of those? Who do you think
I am, Linus L. Torvalds? Why would I only host the source using the product, and
not some other one owned by Microsoft?

It does not depend on git! It's a git remote that is fully independent from
git! Fully independent from that stinking, god-awful, well-established,
well-maintained, reliable codebase...! Instead, you get to have a codebase
based off HOPES and DREAMS! Why install git AND Wenonah, when Wenonah can do it
all? That's right, I am **_CHOOSING_ not to** rely on `libgit2` (or whatever
the Go binding of it is)

That's right, I hardly know what I'm doing, I've barely ever used Go! Why is
there so much useful stuff built in to the standard  library, it's weird, why
don't I need a dependency for zlib, a dependency for  hex, a dependency for
HTTP, and more??? Yes I do use Rust a lot, how could you tell?

## PROGRESS

We can serve an empty refspec... for pushes only... 

We can read the contents of /git-receive-pack requests (sort of...)

```
Service git-receive-pack
PF DATA LEN 433
KIND 1
READ:  334 | i: 346
KIND 2
READ:  49 | i: 395
KIND 3
READ:  18 | i: 413
Command: [OLD] 0000000000000000000000000000000000000000 [NEW] e3d531ebd4d1623f029cc0c9f6bc5ffc07e064dc [NAME] refs/heads/main
Object count:  3
Entry kind:  1
Entry length:  464
--- Entry data ---
tree 0985504255cfe8375477054d496241318051fdb0
author ljpprojects <owner@ljpprojects.org> 1798433805 +1100
committer ljpprojects <owner@ljpprojects.org> 1798433805 +1100
gpgsig -----BEGIN PGP SIGNATURE-----
 
 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazHsDRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAfoFQD+PpyihM/eJbYR2PBYHB3g
 WhBRJKmAwsnjsrkuiUrgeFIBAIU5mlKn3Jk7H60OcVu1oIw24FnOBm8WCvipoSFG
 hPoJ
 =tEc6
 -----END PGP SIGNATURE-----

initial commit

Entry kind:  2
Entry length:  38
--- Entry data ---
100644 README.txt��     |U��}��+M��"
Entry kind:  3
Entry length:  9
--- Entry data ---
Hello :)
```

WOWIE!!! LOOK AT ALL THAT OUTPUT!!! NO IT DOESN'T SUPPORT DELTAS YET, WHY DO YOU
ASK? DID YOU THINK I WAS TESTING IT ON A FRESH REPO WITH ONE FILE BECAUSE I
WANTED TO??

That's it! Don't you see how new this repo is?

## CODE QUALITY

PLEASE PLEASE PLEASE PLEASE PLEASE **DO NOT** USE THIS FOR ANYTHING IMPORTANT
YET (maybe ever?), I DO NOT WRITE GO CODE, I WRITE RUST CODE WITH GO SYNTAX, I
HAVE NO CLUE WHAT IS IDIOMATIC FOR GO, AND I DIDN'T BOTHER TO LEARN IT FOR THIS.

I miss ADTs :(

...

IS WHAT I WOULD SAY IF I WASN'T A FUCKING DIPSHIT!!!!

WORKING CODE IS GOOD CODE, AND THIS CODE SURE WORKS IN ALL THE CASES I HAVE
CHERRY-PICKED TO MAKE THAT STATEMENT TRUE!!
