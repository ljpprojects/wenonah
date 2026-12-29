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
all? That's right, I am CHOOSING not to rely on `git-receive-pack`, OR WHATEVER
SERVICE THE REQUEST WANTS ME TO RUN!!! Too inefficient (my code, as we all know,
is of the utmost performance)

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
CHERRy-PICKED TO MAKE THAT STATEMENT TRUE!!

Here, I'll even make a SECOND commit on that test repo:

```
Command: [OLD] 0000000000000000000000000000000000000000 [NEW] 62a9216df419a931fb39b4be89e38287ac669a33 [NAME] refs/heads/main
Object count:  6
Entry kind:  1
Entry length:  514
--- Entry data ---
tree 4a4986afe8107303b21e014504afcb5c38a68053
parent e3d531ebd4d1623f029cc0c9f6bc5ffc07e064dc
author ljpprojects <owner@ljpprojects.org> 1798460052 +1100
committer ljpprojects <owner@ljpprojects.org> 1798460052 +1100
gpgsig -----BEGIN PGP SIGNATURE-----
 
 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazJSlBsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAd3pQEAkZSLbI+r0USyDpqbWmjq
 UFrswSxodRaOm89k5v+Sg4kBAMUP+mZG4iHwRqhnCBZDna9Fi80SVQ4LenaSboPX
 MAkC
 =yHRC
 -----END PGP SIGNATURE-----

initialer commit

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
n��=�[�|!e�ME.txt$�
Entry kind:  3
Entry length:  130
--- Entry data ---
Hello :)

I think this will come up as a delta, I know Wenonah won't like that... Oh well, maybe one day you'll read this message

Entry kind:  2
Entry length:  38
--- Entry data ---
100644 README.txt��     |U��}��+M��"
Entry kind:  3
Entry length:  9
--- Entry data ---
Hello :)
```

...That worked?

THIRD COMMIT! I'LL ADD BASE64 NONSENSE

```
Command: [OLD] 0000000000000000000000000000000000000000 [NEW] 348a1ddf790722697ec082e3b500fb12d887fb20 [NAME] refs/heads/main
Object count:  9
Entry kind:  1
Entry length:  515
--- Entry data ---
tree 7a9e061efb8965ed9559488c554df8d11208b0f0
parent 62a9216df419a931fb39b4be89e38287ac669a33
author ljpprojects <owner@ljpprojects.org> 1798460189 +1100
committer ljpprojects <owner@ljpprojects.org> 1798460189 +1100
gpgsig -----BEGIN PGP SIGNATURE-----
 
 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazJTHRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAdELgEAvVsk4ycMJL1Xe3YHkf+I
 R0NGWVs1y4ZyykGhN8N7wwkBAOcuHMQa+O9XhwrHlhCwdwu6Ea73khFpgY4Al6eY
 DLIP
 =sBTA
 -----END PGP SIGNATURE-----

initialest commit

Entry kind:  1
Entry length:  514
--- Entry data ---
tree 4a4986afe8107303b21e014504afcb5c38a68053
parent e3d531ebd4d1623f029cc0c9f6bc5ffc07e064dc
author ljpprojects <owner@ljpprojects.org> 1798460052 +1100
committer ljpprojects <owner@ljpprojects.org> 1798460052 +1100
gpgsig -----BEGIN PGP SIGNATURE-----
 
 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazJSlBsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAd3pQEAkZSLbI+r0USyDpqbWmjq
 UFrswSxodRaOm89k5v+Sg4kBAMUP+mZG4iHwRqhnCBZDna9Fi80SVQ4LenaSboPX
 MAkC
 =yHRC
 -----END PGP SIGNATURE-----

initialer commit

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
Entry length:  89
--- Entry data ---
n��=�[�|!e�100644 not-a-music-file.base64�h �o�L��[
                                                   ���U^
Entry kind:  3
Entry length:  130
--- Entry data ---
Hello :)

I think this will come up as a delta, I know Wenonah won't like that... Oh well, maybe one day you'll read this message

Entry kind:  3
Entry length:  133529
--- Entry data ---
SUQzBAAAAAAAIlRTU0UAAAAOAAADTGF2ZjYzLjEuMTAyAAAAAAAAAAAAAAD/+1AAAAAAAAAAA...K+o9xEpMQU1FNC4wqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqg==

Entry kind:  2
Entry length:  38
--- Entry data ---
n��=�[�|!e�ME.txt$�
Entry kind:  2
Entry length:  38
--- Entry data ---
100644 README.txt��     |U��}��+M��"
Entry kind:  3
Entry length:  9
--- Entry data ---
Hello :)

```
...
WELL SHIT. I GUESS GIT IS RESPECTING THE FACT THAT I DON'T SEND DELTA
CAPABILITIES. THAT OR I AM VEEEEEEEERY LUCKY. JUST WAIT TILL IT CAN ACTUALLY
STORE THE DATA YOU SEND TO IT!

I swear to GOD if there is some postgres or mysql or even just a plain old SQL
module in the standard library I will LOSE IT.

HOLY SHIIIIIIIIT IS THIS WHAT IT FEELS LIKE TO USE A **REAL** PROGRAMMING
LANGUAGE? SURE, MAYBE I DO STILL NEED A DRIVER FOR MY DATABASE OF CHOICE, BUT
THERE IS A STANDARDISED. BUILTIN. MODULE. FOR SQL. IN THE STDLIB!!!!!! WHY HAVE
I BEEN USING RUST ALL THIS TIME????
