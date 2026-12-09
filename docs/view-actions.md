# View-owned header actions

Each view can supply a complete `Page.ViewActions` configuration:

```go
ui.Page{
    Content: "recipe-detail",
    Back: "/recipes",
    ViewActions: &ui.ViewActions{
        Links: []ui.Link{{Label: "Cook", URL: "/cook/42", Icon: "play"}},
        Template: "recipe-detail-controls",
    },
}
```

`Links`, `Menus`, `LeadingMenus`, `Search`, and the optional application action
`Template` belong to this view only. They replace—not append to—the legacy
`Page.Actions`, `ToolbarLinks`, `ToolbarMenus`, `LeadingMenus`, `Search`, and
`Toolbar` fields. An empty `&ui.ViewActions{}` explicitly requests no controls.
Templates receive `Page` and can read application data from `.Data`.

Declare search and category-filter menus only in the collection view. A detail
view declares its own item actions; the shell still owns destinations, Back,
tabs, overflow, and control appearance. Explicit view search is independent of
`Page.Main`. Omitting `ViewActions` preserves the old API for existing clients.
