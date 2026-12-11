// SPDX-License-Identifier: MIT
// Provenance: original

// Playground logic of the landing page, without the DOM, so that Node.js
// can test it: loading the module once, rendering sources as SVG, the
// examples, and the download of a result. page.mjs connects it to the page.

// examples are the diagrams the visitor can pick. They are all types that
// the WebAssembly build renders without Graphviz.
export const examples = [
  {
    name: 'Sequence diagram',
    source: `@startuml
Alice -> Bob: Authentication Request
Bob --> Alice: Authentication Response

Alice -> Bob: Another authentication Request
Alice <-- Bob: Another authentication Response
@enduml
`,
  },
  {
    name: 'Sequence diagram with groups and notes',
    source: `@startuml
actor Customer
participant Shop
database Stock

Customer -> Shop : order(item)
activate Shop
Shop -> Stock : reserve(item)
alt item in stock
  Stock --> Shop : reserved
  Shop --> Customer : confirmation
else out of stock
  Stock --> Shop : none left
  Shop --> Customer : apology
end
deactivate Shop
note right of Customer : groups, notes\\nand activations
@enduml
`,
  },
  {
    name: 'Activity diagram',
    source: `@startuml
start
:Read the diagram source;
if (Valid syntax?) then (yes)
  :Lay out the diagram;
  :Write the SVG;
else (no)
  :Draw the error image;
endif
stop
@enduml
`,
  },
  {
    name: 'Activity diagram with swimlanes and a loop',
    source: `@startuml
|Writer|
start
repeat
  :Edit the source;
  |gopuml|
  :Render the diagram;
  |Writer|
repeat while (Looks right?) is (no) not (yes)
:Commit the diagram;
stop
@enduml
`,
  },
  {
    name: 'Activity diagram (legacy syntax)',
    source: `@startuml
(*) --> "Scan the parcel"
"Scan the parcel" --> "Print the label"
"Print the label" --> (*)
@enduml
`,
  },
  {
    name: 'Class diagram',
    source: `@startuml
class Order {
  number : String
}
class LineItem {
  quantity : Integer
}
Order "1" *-- "1..*" LineItem : contains
@enduml
`,
  },
  {
    name: 'Object diagram',
    source: `@startuml
object order42
order42 : number = 42
object coffee
coffee : quantity = 2
order42 --> coffee : contains
@enduml
`,
  },
  {
    name: 'Use case diagram',
    source: `@startuml
left to right direction
actor Reader
usecase "Find a book" as Search
usecase "Borrow a book" as Borrow
Reader --> Search
Reader --> Borrow
@enduml
`,
  },
  {
    name: 'Component diagram',
    source: `@startuml
[Storefront] --> [Catalog] : search
[Storefront] --> [Checkout] : buy
[Checkout] --> [Payments] : charge
@enduml
`,
  },
  {
    name: 'Deployment diagram',
    source: `@startuml
node "Application server" {
  component "Orders API" as api
}
database "Order history" as db
api --> db : SQL
@enduml
`,
  },
  {
    name: 'ArchiMate diagram',
    source: `@startuml
archimate #Business "Customer" <<business-actor>> as customer
archimate #Application "Online store" <<application-component>> as store
customer --> store : uses
@enduml
`,
  },
  {
    name: 'State diagram',
    source: `@startuml
[*] --> Draft
Draft --> Review : submit
Review --> Draft : request changes
Review --> Published : approve
Published --> [*]
@enduml
`,
  },
  {
    name: 'Packet diagram',
    source: `@startpacketdiag
packetdiag {
  0-3: Version
  4-7: Flags
  8-15: Message type
  16-31: Payload length
}
@endpacketdiag
`,
  },
  {
    name: 'Gantt chart',
    source: `@startgantt
Project starts 2026-09-07
[Build prototype] lasts 3 days
[Test prototype] lasts 2 days
[Test prototype] starts at [Build prototype]'s end
@endgantt
`,
  },
  {
    name: 'Mind map',
    source: `@startmindmap
* Community garden
** Plants
*** Herbs
*** Vegetables
** Supplies
*** Seeds
*** Tools
@endmindmap
`,
  },
  {
    name: 'Work breakdown structure (WBS)',
    source: `@startwbs
* Book launch
** Manuscript
*** Editing
*** Proofreading
** Printing
*** Cover
*** Binding
@endwbs
`,
  },
  {
    name: 'Timing diagram',
    source: `@startuml
clock clk with period 10
concise "Sensor" as S
@0
S is Idle
@clk*2
S is Sampling
@clk*4
S is Idle
@enduml
`,
  },
  {
    name: 'Salt wireframe',
    source: `@startsalt
{
  Search catalog | "garden tools"
  [X] In stock only
  [Search]
}
@endsalt
`,
  },
  {
    name: 'Entity-relationship diagram (Chen)',
    source: `@startchen
entity AUTHOR {
  Name
}
entity BOOK {
  ISBN <<key>>
  Title
}
relationship WROTE {
}
WROTE -N- AUTHOR
WROTE -N- BOOK
@endchen
`,
  },
  {
    name: 'JSON diagram',
    source: `@startjson
{
  "name": "City Library",
  "hours": { "open": "09:00", "close": "18:00" },
  "sections": ["Fiction", "History"]
}
@endjson
`,
  },
  {
    name: 'YAML diagram',
    source: `@startyaml
catalog:
  branch: Riverside
  formats:
    - Paperback
    - Audiobook
@endyaml
`,
  },
  {
    name: 'HCL diagram',
    source: `@starthcl
resource "aws_instance" "catalog" {
  instance_type = "t3.micro"
  tags = {
    Name = "catalog"
  }
}
@endhcl
`,
  },
];

// describe returns the text of a render error: its message, with its line
// when the message does not name it.
export function describe(error) {
  if (error.line && !error.message.includes(`line ${error.line}`)) {
    return `Line ${error.line}: ${error.message}`;
  }
  return error.message;
}

// download returns the file of a successful result, or null for an error.
export function download(result) {
  if (!result || result.error || !result.svg) {
    return null;
  }
  return { filename: 'diagram.svg', blob: result.svg };
}

// createPlayground returns a playground whose module comes from load, a
// function that resolves to an object with render(source, options), as
// load() of plantuml.mjs does. Nothing is loaded before activate or render.
export function createPlayground(load) {
  let module;
  let status = 'idle';
  let latest = 0;
  return {
    // status is idle, loading, ready or failed.
    get status() {
      return status;
    },

    // activate loads the module once. It resolves when it is loaded and
    // rejects when it cannot be.
    activate() {
      if (!module) {
        status = 'loading';
        module = Promise.resolve()
          .then(load)
          .then(
            (m) => {
              status = 'ready';
              return m;
            },
            (err) => {
              status = 'failed';
              throw err;
            },
          );
      }
      return module;
    },

    // render renders source as SVG. It resolves to null when a newer render
    // started in the meantime, else to { svg, error, width, height }: svg is
    // a Blob of the SVG (the error image for an error), error is null or
    // { kind, message, line, text }.
    async render(source) {
      const n = ++latest;
      const plantuml = await this.activate();
      const r = await plantuml.render(source, { format: 'svg' });
      if (n !== latest) {
        return null;
      }
      return {
        svg: r.data ? new Blob([r.data], { type: 'image/svg+xml' }) : null,
        error: r.error ? { ...r.error, text: describe(r.error) } : null,
        width: r.width,
        height: r.height,
      };
    },
  };
}
