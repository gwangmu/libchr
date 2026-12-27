# Chronicle Chart Format Specification

## Introduction

The Chronicle chart format is a format intended for recording a subject's lifetime history on a timeline.

### Versioning

The format follows the [calendar versioning scheme](https://calver.org/), "YY.MM.N", where "YY" and "MM" are the last two digits of the zero-padded release year and the month in the Gregorian calendar, and "N" is a sequential release number starting from "1" each month. Note that this is about the _format_ version, **not the _file_ version**. The lowest version is `26.09.1`.

### Principle

The format is intended to record the _whole lifetime_ of a subject, so becoming inaccessible in some way (e.g., if an editing tool is discontinued) potentially means losing the entire history of the subject. To prevent this destructive scenario, the format is designed based on the following principles:

 - The format should be _easy to acces_. Even without detailed knowledge of the specification, users should be able to investigate and manipulate it under reasonable circumstances.
 - The format should be _lenient_ so that some deviations from the specification shouldn't invalidate the whole file.
 - The format should be _backward compatible_; otherwise, a file may not be accessible if a tool does not support an old format.

The format implements the above principles as follows:

 - The format is based on the [zip64](https://pkware.cachefly.net/webdocs/casestudies/APPNOTE.TXT) and the [TOML](https://toml.io/en/) formats so users may investigate or manipulate it with normal compression tools and text editors available on most platforms. The format is also _publicly open_ (MIT License).
 - The format attempts to _auto-correct_ the deviations from the specification in a sensible way, and reports them when it does.
 - A recent version of the format is a _strict superset_ of any preceding versions.

## Specification

### Object Taxonomy

The format consists of _objects_ that specify a dedicated aspect of the chart. Objects are divided into four categories: common, preamble, major, and chart. 

 - Common object: chart-independent generic concepts embedded in other objects.
 - Preamble object: introductory information about the chart.
 - Major object: information that makes up the chart.
 - Chart object: a chart itself.

The enclosing object can override the default values of its constituent objects. 

### Structure

A file is a chart object represented in zip64 format, containing the main chart in the `.chart` directory and asset files outside it. The main chart finds the constituent objects at the following paths:

 - Metadata object: in the `.meta` file
 - Header object: in the `.chart/header` file
 - Subject object: in the `.chart/subject` file
 - Event objects: files in the `.chart/events` subdirectory
 - Annex objects: files in the `.chart/annexs` subdirectory
 - Import objects: files in the `.chart/imports` subdirectory

Each file representing an object is in TOML v1.1.0 format. If the corresponding file or subdirectory does not exist, the object(s) are assumed to be empty. See below for the specifications for each object type. The sample file is in the ["sample" directory](./sample). Below, unless specified, the "chart" refers to the _main_ chart in the file.

Asset files are the non-main-chart data files included in the file, such as images, short video clips, or even other files. Asset files are intended only for data that should be distributed with the file, and it's discouraged to include large data (e.g., long video) as an asset; for large data, it's recommended to place it in/under the directory of the file and to reference it via a [local URI](#URIs). It's illegal to have an asset named `.chart` or `.meta`.

The _default_ is applied when the corresponding field is unspecified or invalid. Unrecognized fields are ignored, reported, and discarded on the next file save. Unrecognized attributes are also ignored and reported, but preserved on the next file save. If not specified separately, the specification is based on the lowest version (`26.09.1`).

### Common Objects

#### Attribute List

 - TOML object: array of strings
 - Default: empty

An attribute list is an array of strings, each representing a colon-separated (`:`) key-value attribute pair. If multiple colons exist in a string, the leftmost colon separates the key-value pair. If no colon exists, the attribute is given an empty value (`""`).

The same attribute key can appear multiple times in an attribute list. In that case, the values for the duplicated attribute key are chained together under the same key.

By default, the `Attrs` field of any major object is considered an attribute list of the enclosing object.

#### Time

 - TOML object: inline table (`Timezone` as string, `Attrs` as an attribute list object, and `Year`, `Month`, `Day`, `Hour`, `Minute`, `Second` as integers)
 - Default: `"UTC"` for `Timezone`, empty for `Attrs`. For integer time components, see below.

A time object consists of six optional integer-typed fields (`Year`, `Month`, `Day`, `Hour`, `Minute`, and `Second`), one optional string-typed field (`Timezone`), and an attribute list (`Attrs`). If no field is specified, the time is considered _unknown_, and the corresponding field in the enclosing object may be omitted in the file. If `Year` or `Month` is unspecified, the time is considered _ambiguous_. If a time is unknown but not infinite, it's considered _floating_.

`Timezone` is a TZ identifier or abbreviation defined in the IANA Time Zone database. Although `Timezone` is `"UTC"` by default, if `Timezone` is unspecified, chart readers may assume the time to be the local time of the subject in the context of the enclosing object. `Attrs` is an attribute list.

Times have four kinds: start date, end date, general date, and amount. All date kinds indicate a date in the specified calendar system, while an amount kind specifies a length of time. The default value of the integer time components differs depending on the kind:

 - For the start and general date kinds, the default value is the **earliest** of the specified details. (e.g., `{ Year = 2026, Month = 1, Day = 1 }` means `01-01-2026 00:00:00` _minus a few nanoseconds_.)
 - For the end date kind, the default value is the **latest** of the specified details. (e.g., `{ Year = 2026, Month = 1, Day = 1 }` means `01-01-2026 23:59:59` _plus a few nanoseconds_.)
 - For the amount kind, the default value is `0` for all components.

The following defines addition and subtraction behavior by operand time types.

 - Between amount kinds: a month and a year are defined as `30` and `365` days, respectively, and zero month and year are legal. The result is an amount kind.
 - Between a date kind and an amount kind: the month and the year length of the amount kind depend on the valid calendar of the date kind. The result is a date kind.
 - Between date kinds: for addition, the right-hand-side operand is assumed to be an amount kind, but it's generally **discouraged**. For subtraction, the result is an amount kind.

Note on subtracting two date kinds: since an end kind is the latest of the specified details, date subtraction may produce a confusing result with one extra spurious second. To avoid this, keep both date-kind times the same. Recognized attributes below:

 - `Approx`: The time is approximate.
 - `Untracked`: At the boundary of a certain period, the time outside this period is untracked.
 - `Emphasized`: The time should be emphasized.
 - `InfinitePast`: The time is infinitely past.
 - `InfiniteFuture`: The time is infinitely future.
 - `Negative`: The specified `Year`, `Month`, `Day`, `Hour`, `Minute`, and `Second` are negated.

#### Name

 - TOML object: inline table (`First`, `Middle`, `Last` as strings, and `Attrs` as an attribute list object)
 - Default: empty for all fields

A name object consists of three optional string-typed fields (`First`, `Middle`, and `Last`) and an attribute list object (`Attrs`). If no field is specified, the name is considered _unknown_, and the corresponding field in the enclosing object may be omitted in the file. The stringified version concatenates non-empty `First`, non-empty `Middle`, and non-empty `Last`, separated by a space.

#### ID

 - TOML object: string
 - Default: empty

An ID object is a string that represents the _intrinsic_ ID of the enclosing object ("intrinsic ID": see [ID Qualification](#ID-Qualification) for more). An intrinsic ID should be distinguished from the intrinsic IDs of other chart-local objects.

Across the file load/save boundary, a duplicate, invalid, or empty ID object is assigned a new unique intrinsic ID, and its old value is added to the enclosing object's attribute list with a key `OldID` (if it was non-empty).

#### Note

 - TOML object: multi-line string
 - Default: empty

A note object is a specialized string with time-demarcation capability. A time tag is a full line in the format `<!-- Edit: yyyy-mm-dd hh:MM:ss (tz) -->`, where:

 - `yyyy`: Year (4 digits, zero-padded)
 - `mm`: Month (2 digits, zero-padded)
 - `dd`: Day (2 digits, zero-padded)
 - `hh`: Hour (2 digits, 24-hour system, zero-padded)
 - `MM`: Minute (2 digits, zero-padded)
 - `ss`: Second (2 digits, zero-padded)
 - `tz`: Timezone ("identifier" in the [IANA database](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones))

The lines are regarded as created/edited at the preceding time tag (or at _unknown_ time if there is no preceding time tag). In time tags, the time portion (`hh:MM:ss`) can omit seconds (`:00` assumed) or entirely be omitted (`00:00:00` assumed). `tz` (Timezone) can also be omitted (`UTC` assumed). Unrecognized time tags are assumed to be _unknown_ and are reported to users. Times in time tags are always considered Gregorian.

In time tags, multiple whitespaces between fields are regarded as one whitespace, and there must be at least one whitespace between the day (`dd`) and the hour (`hh`), if any. An empty line above each time tag is ignored.

Posthumously editing the lines after the tagged time is strongly discouraged. For this purpose, the front-end tool should (at least) warn users if they attempt to edit any lines whose time tag is not the latest, or lines with the latest time tag more than 30 days after. Lines with unknown time tags are not subject to this.

A note can have a title with `<!-- Title: <title> -->` as the first line of the note body, where `<title>` is a note's title. `<title>` is stripped of the surrounding whitespace.

Lines don't have to be sorted by time tags in the file, but the front-end tool may provide this functionality. If it does, it's recommended that lines with unknown time tags be in the same sorting unit as the closest preceding known time tag, and lines at the beginning with no time tag be fixed there.

The note object is _sliced_ along time tag boundaries, meaning any formatting elements across multiple time tags are unsupported. See [inside notes](#Inside-Notes) for referencing objects in notes. 

### Preamble Object

#### Metadata

The metadata object specifies the unencrypted information of the chart. Fields below:

 - `Password`: (string) `bcrypt`-encrypted chart password.

Note that the metadata object is _unencrypted_ under any circumstance; other objects are encrypted with a non-empty chart password (which itself is encrypted in `Password` with `bcrypt`).

#### Header

The header object specifies basic information about the file. Fields below:

 - `FormatVersion`: (string) The format version of this file. (default: the lowest version)
 - `CalendarSystem`: (string) The calendar system that the [time objects](#Time) will use. (default: `"Gregorian"`)
 - `NoteFormat`: (string) The format of notes for [chart-local events](#Event). (default: `"Markdown"`)

#### Subject

The subject object specifies basic information about the file's subject. The subject is primarily a person, but it can also be a non-person, such as a group of people (e.g., race, country, company, friend group, ...) or a time-sensitive event sequence (e.g., global conflict, curriculum, public gathering, ...). Fields below:

 - `Name`: (name object) The name of the subject. (default: name object default)
 - `StartDate`: (time object) The start date of this subject. For a human subject, this is considered their birthday. (default: time object default, _date kind_)
 - `EndDate`: (time object) The end date of this subject. For a human subject, this is considered their date of death. (default: time object default, _date kind_)
 - `Sex`: (string) The _congenital_ sex of this subject. (default: empty)

Note on the _identified_ sex: Because the identified gender can change over time, it's better to specify it as a [period](#Event) in a separate category (e.g., "Identified Gender") rather than as a field in the subject object that lacks the representation capability of the passage of time.

Unknown `StartDate` and `EndDate` are considered infinite past and future, respectively.

### Major Objects 

Major objects are divided into two _kinds_: chart-local and imported. Chart-local objects are those contained in the current file. Imported objects are those imported from other files via [import objects](#Import). 

#### Event

An event object is a fundamental object of the file. It describes a specific event or period during the subject's lifetime. Note that _period_ is not a syntactic concept in the format because the boundary between an event and a period is unclear. Instead, the format does not distinguish them and uses the same event object,

Event objects have two _types_: plain and embedding. Plain event objects have no external reference (except in their notes). Embedding event objects embed an external event object or an entire external file. Fields below:

 - `ID`: (ID object) The ID of the event. Must be "e[0-9]+". (default: ID object default)
 - `Title`: (string) The descriptive summary ("title") of the event. (default: empty)
 - `Category`: (string) The category of the event. (default: empty)
 - `StartDate`: (time object) The start date of the event. (default: time object default, _start date kind_)
 - `EndDate`: (time object) The end date of the event. (default: time object default, _end date kind_)
 - `EmbedChart`: (string) The URI to an embed-target file as a "subchart". See [referencing](#Referencing) for a valid URI. (default: empty)
 - `EmbedEvent`: (string) The URI to an embed-target event. See [referencing](#Referencing) for a valid URI. (default: empty)
 - `Note`: (note object) The note of the event. (default: note object default)

An event object is _embedding-typed_ with a non-empty `EmbedChart` or `EmbedEvent` field (_plain-typed_ otherwise). The `EmbedChart` and `EmbedEvent` fields are mutually exclusive; if they both exist, `EmbedEvent` is preferred, and the front-end tool should report that the other was ignored. `EmbedChart`s can reference the current file, and `EmbedEvent`s can reference an event in the current file. See [referencing](#Referencing) for nested references.

The event embedded through `EmbedEvent` is _not_ subject to any offset of the import objects in between. See the [import object](#Import) for offsets.

For event-embedding event objects, specifying `StartDate`, `EndDate`, and `Title` will override the embedded event's `StartDate`, `EndDate`, and `Title`, respectively. For chart-embedding event objects, specifying `Title` will override the subchart subject's stringified `Name`. `Note` is valid for all event object types.

`StartDate` should be earlier than or equal to `EndDate`; otherwise, the dates are swapped across the file load/save boundary. 

If either `StartDate` or `EndDate` is floating, it is assumed to be infinitely past or future; this means the event is ongoing if `EndDate`s are unknown both for the event and for the subject. If either `StartDate` or `EndDate` is ambiguous, the year or the month is auto-calculated to the closest valid year or month from the unambiguous counterpart. If both `StartDate` and `EndDate` are floating, the front-end tool should display these events separately and not on the timeline. Recognized attributes below:

 - `ContinuedFrom:<qual_id>`: This event is continued from another event with a qualified ID `<qual_id>`. See [ID Qualification](#ID-Qualification) for a qualified ID.
 - `AmbiguousPeriod`: This event has an ambiguous period overall.

Note on the distinction between chart-embedding event objects and [import objects](#Import): An external file embedded via a chart-embedding event object is still a separate file, so the categories in each chart remain separate. In contrast, an external file imported via an import object is _merged_ into the current file, so the imported event objects are included in the same-name category along with chart-local event objects. 

Note on the distinction between `AmbiguousPeriod` and `Approx` start/end dates: An event may set `Approx` start/end dates if they are independently approximate, and/or set the `AmbiguousPeriod` attribute if the temporal information of the entire event (e.g., duration or approximate start/end dates with wide margins) is largely uncertain.

#### Annex

An annex object represents data attached to the file: photos, text snippets, links, etc. Fields below:

 - `ID`: (ID object) The ID of the annex. Must be "a[0-9]+". (default: ID object default)
 - `Title`: (string) The descriptive title of the annex. (default: empty)
 - `CreateDate`: (time object) The creation time of the annex. (default: time object default, _general date kind_)
 - `Links`: (array of strings) The URIs to attached data. (default: empty)
 - `Note`: (note object) The note of the annex. (default: note object default)

Recognized attributes below:

 - `AttachTo:<qual_id>`: attach this annex to the object with a qualified ID `<qual_id>`. Chained attachments (e.g., an event object `e001` attaching an annex object `a002` that attaches another annex object `a003`) are flattened to the same-level attachments at the final referenced object. This attribute is ignored if `<qual_id>` is itself.
 - `ExtraNoteOf:<qual_id>`: use the `Note` of this annex object as an _extra note_ of the object with a qualified ID `<qual_id>`. This is useful if the target object is imported, so there is no direct way to add notes on it. An object can have multiple extra notes, and the front-end tool must treat each extra note (and the normal note) separately.

#### Import

An import object declares an external file to merge into the current file, adding the event objects inside to the same-name category or creating new categories if they don't already exist. See [referencing](#Referencing) for the nested import limit. Fields below:

 - `ID`: (ID object) The ID of the import. Must be "i[0-9]+". (default: ID object default)
 - `Link`: (string) The URI to an import-target file. See [referencing](#Referencing) for a valid URI. (default: empty)
 - `MaskStartDate`: (time object) The mask start date of the import. (default: time object default, _start date kind_)
 - `MaskEndDate`: (time object) The mask end date of the import. (default: time object default, _end date kind_)
 - `MaskCategories`: (array of strings) Mask categories to import. (default: all)
 - `Offset`: (time object) The offset date applied to all imported event objects' dates. (default: time object default, _amount kind_)
 - `Note`: (note object) The note of the import. (default: note object default)

`MaskStartDate` and `MaskEndDate` are a _period mask_ for imported events. Specifically, after treating unknown or ambiguous `MaskStartDate` and `MaskEndDate` the same way as other [event objects](#Event),

 - For the event objects with unknown or ambiguous `MaskStartDate` and `MaskEndDate`, they are imported unconditionally. 
 - For the event objects that ended before `MaskStartDate` or started after `MaskEndDate`, they are not imported.
 - For the event objects that started after `MaskStartDate` and ended before `MaskEndDate` (inclusive), they are imported as they are.
 - For the event objects that started between `MaskStartDate` and `MaskEndDate` (exclusive) but ended after `MaskEndDate`, their `MaskEndDate` is corrected to the import object's `MaskEndDate` with an `Untracked` attribute.
 - For the event objects that ended between `MaskStartDate` and `MaskEndDate` (exclusive) but started before `MaskStartDate`, their `MaskStartDate` is corrected to the import object's `MaskStartDate` with an `Untracked` attribute.

Annex objects follow the same criteria above with `CreateDate`. Import objects are exempt from the `MaskStartDate` and `MaskEndDate` mask. The floating `MaskStartDate` or `MaskEndDate` is considered infinitely past or future, respectively. 

`MaskCategories` also acts as a _category mask_ for imported events, meaning only the event objects in specified categories are imported. `Offset` is applied after all masking. Recognized attributes below:

 - `ExcludeCategory:<name>`: don't import the events in the category `<name>`. This category will not be imported even if it is specified in `Categories`.

Note: use [embedding event objects](#Event) to import individual event objects.

### Chart Object

A chart object represents the entire chart described in a file. A valid file must have a `chr` file extension. An _empty_ chart is defined as a chart with empty major objects.

### ID Qualification

There are three types of IDs: _intrinsic_ and _qualified_. The intrinsic ID is the one directly specified in the object. The qualified ID is the intrinsic ID prefixed with the IDs of the objects through which the corresponding object is included (i.e., imported or embedded) in the current file. The IDs in a prefix are separated by slashes (`/`), and the object IDs with fewer nesting levels should come first. For chart-local (i.e., not included) objects, the prefix is empty. Some examples below:

 - For an event object `e001` that was chart-local, the qualified ID is `e001`.
 - For an event object `e002` that was imported through an import object `i001`, the qualified ID is `i001/e002`.
 - For an event object `e003` that was imported through an import object `i002`, which in turn was imported through an import object `i001`, the qualified ID is `i001/i002/e003`.
 - For an event object `e004` that was embedded through a chart-embedding event object `e999`, the full qualified ID is `e999/e004`, while the local qualified ID is `e004`.

The example above describes only the qualified IDs of event objects, but the same applies to any objects with intrinsic IDs (e.g., annex and import objects).

A qualified ID can be _relative_ to a subchart; in this case, the ID prefix below this subchart level is cut. For example, in the final example, the qualified ID of `e004` relative to its associated subchart is just `e004` because `e999`. A qualified ID is _absolute_ if it's relative to the bottom-most (i.e., root) subchart.

### Referencing

#### URIs

URIs fall into three kinds: _asset_, _local_. and _web_. The asset URI references an asset file included in the file, represented as a relative path _not trailed by `./`_. The local URI references a file in the local filesystem, represented as an absolute path or a relative path _trailed by `./`_ (relative to the directory of the file). The web URI references a web resource, represented as a web URL. Asset and local URIs use a forward slash (`/`) as the path separator, regardless of the underlying platform.

If a URL resolves to a file, it can be suffixed with `?id=<qual_id>` to reference a major object inside it (`<qual_id>`: the object's qualified ID). For example, an event object `e001` in a file at `/home/john/chart.chr` has a local URI of `/home/john/chart.chr?id=e001`. As an exception, the web URI may follow a different provider-dependent rule to reference contained major objects. 

#### Inside Notes

In [event notes](#Event), if an object is specified as the source path or address, it should follow the format `@<kind>:<uri>@`, where `<kind>` is `Event`, `Annex`, `Import`, or `Chart`, and `<uri>` is either a local or a web URI of the object. For example, a Markdown note may embed an image of a chart-local annex object `a001` with `![](@Annex:a001@)`. Note that directly using the URI of a file (e.g., `[Link to chart](/home/john/chart.chr)`) may be syntactically valid to the note format, but the front-end tool doesn't have to recognize such a URI as a file.

Embedding images directly via a path or a web address is highly discouraged (e.g., `![](/home/john/image.png)`) as they create fragile external dependencies on the file. If any such cases are discovered, the front-end tool should report them and provide an option to include such images as [annex objects](#Annex) across the file load/save boundary.

By default, nested references are limited to 10 times, but the front-end tool may adjust this. If the nested reference exceeds the limit, the front-end tool should report this and treat the final referenced object as an empty object of the same type.
