# JIRA Clone

## Problem Statement
We will build a JIRA clone for the terminal.
We will build two primary features in JIRA:

1. EPIC CRUD
2. Story CRUD

## Stage 2
__Navigation for Epics and Stories__

Here are the navigable pages to build for this stage:
* Epic List
* Epic Details
* Story Details

## Template
In the same folder as this README, you will find the corresponding template to get started with.

Please note - The template structure isn't the ONLY way to build/complete the project. You may:

1. Build the project following the template completely;
2. Ignore the provided template and build everything from the group up, then check the differences;
3. Take a more hybrid approach -- seek inspirations from the template, then establish your own style.

The structure of the template looks like this:
```text
/[stage 2 root folder]      <-- you're here
    |__ /main
           |__ main.go
    |__ /renderer
           |__ navigator.go
           |__ renderer.go
           |__screen.go
    |__ /storage
           |__ storage.go
           |__ storage.json
           |__ test_data.json
    |__ /tasks
           |__ tasks.go
    |__ go.mod
    |__ README.md
```

### Pages

In `renderer/pages.go`, there are structs for `EpicList`, `EpicDetails` and `StoryDetails`, which implement a common interface `Page`. `Page` has an interface method `show()` which (upon execution) will print out Epic/Story information, prompts, buttons etc.

### Navigator

In `renderer/navigator.go`, there's the `Navigator` interface with `show()` and `navigate()` methods.

`Navigator.show()` shows Epic/Story information, prompts, buttons etc. of the `CurrentPage`.

`Navigator.navigate()` helps navigate through different pages based on user input. 

### Renderer

In `renderer/renderer.go`, there is struct `Renderer` and a singleton instance of this struct.

`init()` initializes the `Renderer` singleton, as well as the `JsonDB` instance and `Navigator` instance `Renderer` consists.

### Main

Finally, everything gets kicked off in `main/main.go`.

### Todos
There are `// Todo`'s throughout the template, which you're expected to complete. Again, keep in mind the template structure isn't the ONLY way of implementation. If you feel certain components should be rearranged, do so!

Also, consider discussing why you like (or didn't like) the approach the template suggests with others in the Discord Bootcamp channels!   