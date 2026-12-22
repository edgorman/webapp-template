Feature: Notes

  Rule: NOTES-1 A private note is invisible to everyone but its owner

    Refusing with 404 rather than 403 never confirms that the note exists.

    Background:
      Given ann has a public note "essay"
      And ann has a private note "diary"

    Scenario Outline: Opening a note
      When <caller> sends GET /notes/<note>
      Then the response is <status>

      Examples:
        | caller | note  | status |
        | ann    | diary | 200    |
        | bob    | diary | 404    |
        | nobody | diary | 404    |
        | nobody | essay | 200    |

    Scenario Outline: Listing notes, newest first
      When <caller> sends GET /notes
      Then the notes are "<listed>"

      Examples:
        | caller | listed       |
        | ann    | diary, essay |
        | bob    | essay        |
        | nobody | essay        |

    Scenario: Making a public note private hides it
      When ann sends PUT /notes/essay with
        | title      | essay   |
        | body       |         |
        | visibility | private |
      Then the response is 200
      When bob sends GET /notes/essay
      Then the response is 404
      When nobody sends GET /notes
      Then the notes are ""

  Rule: NOTES-2 Only its owner may change a note

    Scenario Outline: Deleting a note
      Given ann has a <visibility> note "draft"
      When <caller> sends DELETE /notes/draft
      Then the response is <status>

      Examples:
        | visibility | caller | status |
        | public     | ann    | 204    |
        | public     | bob    | 403    |
        | private    | bob    | 404    |

    Scenario Outline: Editing a note
      Given ann has a <visibility> note "draft"
      When <caller> sends PUT /notes/draft with
        | title      | mine now |
        | body       |          |
        | visibility | public   |
      Then the response is <status>

      Examples:
        | visibility | caller | status |
        | public     | ann    | 200    |
        | public     | bob    | 403    |
        | private    | bob    | 404    |

  Rule: NOTES-3 Only someone signed in may write

    Scenario Outline: Writing while signed out
      Given ann has a public note "essay"
      When nobody sends <method> <path> with
        | title      | mine now |
        | body       |          |
        | visibility | public   |
      Then the response is 401

      Examples:
        | method | path         |
        | POST   | /notes       |
        | PUT    | /notes/essay |
        | DELETE | /notes/essay |
