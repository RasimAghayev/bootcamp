# JIRA Clone

## Problem Statement
We will build a JIRA clone for the terminal.
We will build two primary features in JIRA:

1. EPIC CRUD
2. Story CRUD

## Stage 1
__DAO for Epics and Stories__

Here are the todos:
1. Build Go models given the Test Data.
2. Build DAO, which performs CRUD operations on Epics and Stories.

## Template
In the same folder as this README, you will find the corresponding template to get started with.

Please note - The template structure isn't the ONLY way to build/complete the project. You may:

1. Build the project following the template completely;
2. Ignore the provided template and build everything from the group up, then check the differences;
3. Take a more hybrid approach -- seek inspirations from the template, then establish your own style.

The structure of the template looks like this:
```text
/[stage 1 root folder]      <-- you're here
    |__ /storage
           |__ storage.go
           |__ storage.json
           |__ test_data.json
    |__ /tasks
           |__ tasks.go
    |__ go.mod
    |__ README.md
```

### Test Data

In `storage/test_data.json`, you can find how the database for this project is structured:
```json
{
  "last_task_id": 2,
  "epics": {
    "0": {
      "id": 0,
      "title": "Epic - Project 1",
      "description": "This is Project 1 for the Bootcamp",
      "status": "IN_PROGRESS",
      "story_ids": [
        2,
        3
      ]
    }
  },
  "stories": {
    "1": {
      "id": 1,
      "title": "Story - Project 1 Solution",
      "description": "Please provide full implement for Project 1",
      "status": "CLOSED"
    },
    "2": {
      "id": 2,
      "title": "Story - Project 1 README",
      "description": "Please create README file for Project 1",
      "status": "IN_PROGRESS"
    }
  }
}
```
These are the components:

`last_task_id`

This is an incrementing integer unique ID assign to an Epic or a Story on its creation.

    
For example, let's say that there are no previously created tasks (Epic/Story), and we are creating the first ever Epic. This Epic will be assigned with an ID of `0`. The next task to be created, can be an Epic or Story, an ID of `1` will be assigned.

`epics`

This is a map with Epic IDs as keys and Epics as values.

An Epic is composed of ID, title, description, status, and Story IDs.

The ID of an Epic is automatically assigned with `last_task_id` + 1.

Epic title and description are user-defined.

Epic status is user-defined and can be `OPEN`, `IN_PROGRESS`, `RESOLVED` or `CLOSED`

Story IDs are IDs of Stories created under this Epic.

`stories`

This is a map with Story IDs as keys and Stories as values.

A Story is composed of ID, title, description, and status.

The ID of an Story is automatically assigned with `last_task_id` + 1.

Story title and description are user-defined.

Story status is user-defined and can be `OPEN`, `IN_PROGRESS`, `RESOLVED` or `CLOSED`

A Story has to exist under one Epic.

### Models

`tasks/tasks.go` is where you will create the Go database models based on the above JSON file.

There are 3 primary structs: Epic, Story and Tasks. Tasks is the composite object to store all the information (about Epics, Stories, etc.) from `storage.json` in runtime.

### Storage
In `storage/storage.go`, `JsonDB` is the interface with all the DAO methods.

In addition to the regular CRUD methods (eg. selectEpic, createStory, etc.), there are a few important (and already implemented) functions/methods:

`storage.NewTasksDB()`: Calls `JsonDB.loadTasks()` and returns the database instance.

`JsonDB.loadTasks()`: Loads what's in `storage.json` into a runtime cache/object.

`JsonDB.saveTasks()`: Saves the runtime cache/object into `storage.json`

### Todos
There are `// Todo`'s throughout the template, which you're expected to complete. Again, keep in mind the template structure isn't the ONLY way of implementation. If you feel certain components should be rearranged, do so!

Also, consider discussing why you like (or didn't like) the approach the template suggests with others in the Bootcamp Discord channels!   