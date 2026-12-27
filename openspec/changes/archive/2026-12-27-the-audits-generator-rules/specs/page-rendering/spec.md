## ADDED Requirements

### Requirement: The cut of a document reads an svg or a math as markup
The cut of a document, by which the server places the signal table and reads
markers, SHALL read the content of an `svg` or `math` as markup, where a start
tag ending in `/>` closes its element and no element holds raw text, and SHALL
apply HTML's rules again inside the elements whose children are HTML
(`foreignObject`, `desc` and `title` of an `svg`; `mi`, `mo`, `mn`, `ms`,
`mtext`, and `annotation-xml` with an HTML encoding, of a `math`). A start tag
of HTML that breaks out of foreign content, and the end tag of an element
around it, SHALL end it. It is no whole HTML parser: past 512 open elements it
SHALL read all as text up to the end tag of the outermost `svg` or `math`, and
it SHALL take time linear in the page. The scan for password inputs reads in
its own way (capability `forms`).

#### Scenario: After an icon
- **WHEN** a page holds an `svg` or a `math` with a self-closed `title`, `style`, `script`, `textarea` or `template`, before or around a shard
- **THEN** the signal table is placed before the body's end tag and the shard's marker is read (`internal/render` `TestForeignContent`)

#### Scenario: Markup and HTML inside it
- **WHEN** a marker stands in a `title`, `style` or `template` of an `svg`, in a CDATA section, or in a `textarea` of a `foreignObject`
- **THEN** it is read in the first three and not in the CDATA section or the `textarea` (`TestForeignContent`)

#### Scenario: HTML outside an svg
- **WHEN** a page holds `<title/>` outside an `svg` and a `math`
- **THEN** what follows is that title's text (`TestForeignContent`)

#### Scenario: A placement inside an svg
- **WHEN** a shard stands in the `title` of an `svg` of an answer
- **THEN** `ui/uitest` `Shard` finds it (`TestSVGTitleIsMarkup`)

#### Scenario: Elements never closed
- **WHEN** an `svg` holds 131072 elements never closed and as many end tags of nothing open
- **THEN** the table is placed within 2 s (`internal/render` `TestForeignContentDeep`)
