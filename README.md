## Motivation To Create This Project

As part of my GSoC project(https://summerofcode.withgoogle.com/archive/2026/projects/hb6aCL4h)
I had written a client to interact with sigstore in Ruby, as a natural progressor to 
that I was inspired to write a client that can be hosted and reused by any programming
language so that some work can be made redundant of rewriting the client in multiple programming
lanaguges while using sigstore.

## Introduction

Currently to use Sigstore we need to write client files in the language of our codebase,
while some implementations are provided by the sigstore team, dring our time we were not
able to find a library that fulfilled our needs (refer: [text](https://github.com/amishhhaaaa/GSOC-Ruby-2026/blob/main/final_report_gsoc_ruby/final_report_gsoc_ruby.md?plain=1#L53)),
hence I have attempted to design a service that interacts with the codebase using gRPC
and would not need writing of multiple clients in different langauges.

## Implementation

The use of a client after writing it natively inside the codebase looks like the figure below,
![Native client](assets/native-client.png)
thought distributions exist to use the clients provided by the sigstore team, I have attempted 
to add one more client that uses grpc to make a single client that can interact with any programming
langage.
The flow of use for that client looks like,
![General Client](assets/general-client.png)
This would keep the client separate from the codebase and teams would get a general point for
customisation, and we would not need to rewrite code to use sigstore.
