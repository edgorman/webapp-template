Feature: Sharing

  Rule: SHARING-1 A link preview or the sitemap never reveals a private note

    The backend refuses these requests anyway. The Worker checks again, because a cached preview can't be taken back.

    Background:
      Given ann has a public note "essay"
      And ann has a private note "diary"

    Scenario Outline: Pasting a link into a chat
      When a robot opens /note/<note> on the production site
      Then the page title is "<title>"

      Examples:
        | note    | title           |
        | essay   | essay · Example |
        | diary   | Example         |
        | missing | Example         |

    Scenario: Reading the sitemap
      When a robot opens /sitemap.xml on the production site
      Then the page lists "/, /note/essay"

  Rule: SHARING-2 Only the production site may appear in search results

    Scenario Outline: Asking whether to index
      Given ann has a public note "essay"
      When a robot opens <page> on the <site> site
      Then indexing is <indexing>

      Examples:
        | site       | page        | indexing |
        | production | /note/essay | allowed  |
        | staging    | /note/essay | refused  |
        | production | /robots.txt | allowed  |
        | staging    | /robots.txt | refused  |
