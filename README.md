<p align="center">
  <img src="logo.svg" alt="Wenonah Logo (weird 3D thingy, you're not missing out on anything)" width="150" />
</p>

<h1 align="center">Wenonah</h1>



Wenonah is a basic Git remote built in Go. It is designed so that you control
exactly who has access to push changes, while still allowing anyone to pull your
code.

It's core defining feature (and weakness?) is that it does not depend on
`libgit2` or `git` at all. Instead of a wonderful, well maintained, and
reliable codebase, you get my code (written in a language I have incredibly
little experience in)

My opinion on Go is that the standard library is INCREDIBLY generous, this only has 

## PROGRESS

Everything is this README is currently speculative. The most we can currently
do is advertise an empty refspec and parse trees, blobs, ref deltas, and commits.

## Access Control

Wenonah requires that push certificates are sent on push. You can also
configure a repo to require signed commits.

The server's configuration allows you to specify a master list of signing keys
to accept. When you push to the Wenonah remote, it ensures that the push
certificate is signed by one of those keys. You can also configure a repo to
reject new commits that are unsigned at any time (this is the default behaviour
on creation).

### Private Repositories

You can also make a private repo, which allows you to control who can pull and
read from that repo. To do this, Wenonah requires an `Authorization: Basic`
header for all that repo's endpoints.

First, you receive a challenge from the Wenonah server, and then sign it with
your authorised key and send that back to the server. The server then verifies
the signature and creates a token that expires after the specified time, associated with the key used to sign the challenge.

```
$ wenonah auth-token --max-age 90d
VJo+B9eSS/h1ViuHIiKMFuii0egG+eQmLLVueSyLUloG
```

Then when git prompts you for a username and password on a push/pull to a
private repo, use your authorised key's long key ID as the username and the
token you just received as the password.

A header of this form will then be sent with each request to the Wenonah remote:

`Authorization: Basic BASE64(<LONG KEY ID>:<TOKEN>)`

e.g.

```
Authorization: Basic QTY2RDEyNkI1N0FDNkZBQUY3OUY4MEZBMEE0MzM3NTAyMDcyQjQwNzpWSm8rQjllU1MvaDFWaXVISWlLTUZ1aWkwZWdHK2VRbUxMVnVlU3lMVWxvRw==
```

---

<img src="gradlogo.svg" width="100"  alt="The ljpprojects logo, Ragdan kavacem"/>

By [ljpprojects](https://ljpprojects.org)