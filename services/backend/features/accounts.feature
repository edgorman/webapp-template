Feature: Accounts

  Rule: ACCOUNTS-1 A username belongs to one account, whatever its case

    Scenario Outline: Choosing a username
      Given bob has the username "Kestrel"
      And ann has the username "otter"
      When ann sends PUT /users/me with
        | username | <wanted> |
      Then the response is <status> "<message>"

      Examples:
        | wanted  | status | message                                                 |
        | heron   | 200    |                                                         |
        | Otter   | 200    |                                                         |
        | kestrel | 409    | username already taken                                  |
        | me      | 400    | username is reserved                                    |
        | ab      | 400    | username must be 3 characters or more                   |
        | a b c   | 400    | username must contain only letters, digits, and hyphens |

    Scenario: Changing something else keeps the username
      Given ann has the username "otter"
      When ann sends PUT /users/me with
        | bio | Hello |
      Then the response is 200
      When nobody sends GET /users/otter
      Then the response is 200

    Scenario: A username given up is free
      Given ann has the username "otter"
      And bob has the username "kestrel"
      When ann sends PUT /users/me with
        | username | heron |
      Then the response is 200
      When bob sends PUT /users/me with
        | username | otter |
      Then the response is 200

  Rule: ACCOUNTS-2 Deleting an account erases everything it owns

    Nothing the account wrote may outlive it, and its username is free again.

    Scenario: Ann leaves
      Given ann has the username "otter"
      And bob has the username "kestrel"
      And ann has a public note "essay"
      And bob has a public note "reply"
      When ann sends DELETE /users/me
      Then the response is 204
      When nobody sends GET /notes
      Then the notes are "reply"
      When nobody sends GET /users/otter
      Then the response is 404
      When bob sends PUT /users/me with
        | username | otter |
      Then the response is 200

    Scenario: Ann's private notes go too
      Given ann has the username "otter"
      And ann has a private note "diary"
      When ann sends DELETE /users/me
      Then the response is 204
      When ann sends GET /notes
      Then the notes are ""

  Rule: ACCOUNTS-3 Anyone may read a profile, but never its account's id

    Scenario Outline: Reading Ann's profile
      Given ann has the username "otter"
      When <caller> sends GET /users/otter
      Then the response is 200
      And the response doesn't mention "ann"

      Examples:
        | caller |
        | bob    |
        | nobody |
