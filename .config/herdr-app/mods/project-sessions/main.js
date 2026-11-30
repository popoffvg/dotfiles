import { View, div, image, svg } from "gpui-kit";
import { ScrollHandle, h_flex, v_flex } from "gpui-base";
import { agents, layout, openOverlay, panes, run, shared, spaces, theme } from "herdr";

const disclosureWidth = 17;
const disclosureGap = 3;
const iconColumnWidth = 17;
const rowPadding = 5;
const titleGap = 7;

export default class ProjectSessions extends View {
  init() {
    this.spaceDisclosure = new Map();
    this.scroll = ScrollHandle.new();
    this.revealedIndex = -1;
  }

  render() {
    const colors = theme();
    const sidebarWidth = layout()?.children?.find(node => node.id === "sidebar")?.size?.px;
    const compact = sidebarWidth < 160;
    const projectSpaces = spaces();
    const spaceColors = shared("space.colors") ?? {};
    const leadAgents = new Map();
    const leadPanes = new Map();

    for (const agent of agents()) {
      if (!leadAgents.has(agent.tab)) leadAgents.set(agent.tab, agent);
    }
    for (const pane of panes()) {
      const lead = leadPanes.get(pane.tab);
      if (!lead || (pane.program?.agent && !lead.program?.agent)) {
        leadPanes.set(pane.tab, pane);
      }
    }

    const rows = projectSpaces.flatMap(space => {
      const expanded = !compact && (this.spaceDisclosure.get(space.id) ?? space.active);
      const spaceColor = spaceColors[space.id];
      const badgeColor = spaceColor?.startsWith("#") ? spaceColor : colors[spaceColor] ?? colors.accent;
      const branch = ["main", "master"].includes(space.branch) ? null : space.branch;
      const contextLabel = [space.machine, branch].filter(Boolean).join(" · ");
      const spaceLabel = [space.name, space.machine, space.branch, space.folder].filter(Boolean).join(" · ");
      const attention = ["blocked", "done"].includes(space.status);
      const spaceRow = h_flex().id(`project-${space.id}`).h(30).flex_none().px(rowPadding).gap(disclosureGap)
        .items_center().rounded(5).text_color(colors.foreground)
        .bg(space.active && !expanded ? colors.selected : colors.chrome)
        .hover(style => style.bg(colors.hover))
        .on_mouse_down("right", (_event, context) => {
          context.stop_propagation();
          openOverlay({ mod: "menu", kind: "popup", width: 200, height: 260, props: { tab: "space", target: { id: space.id } } });
        })
        .when(!compact, row => row.child(h_flex().id(`toggle-${space.id}`).size(disclosureWidth).flex_none()
          .items_center().justify_center().text_color(colors.dim).cursor_pointer()
          .tooltip(expanded ? "Collapse sessions" : "Expand sessions")
          .on_click((_event, context) => {
            context.stop_propagation();
            this.spaceDisclosure.set(space.id, !expanded);
            context.notify();
          }).child(svg(expanded ? "mods/workspace-chrome/chevron-down.svg" : "mods/workspace-chrome/chevron-right.svg").size(11))))
        .child(h_flex().id(`select-${space.id}`).h_full().flex_1().min_w(0).gap(titleGap).items_center()
          .font_medium().tooltip(spaceLabel).cursor_pointer()
          .on_click((_event, context) => {
            this.spaceDisclosure.delete(space.id);
            run("space.select", { id: space.id });
            context.notify();
          })
          .child(h_flex().size(iconColumnWidth).flex_none().rounded(5).justify_center().items_center()
            .bg(badgeColor).text_color("#ffffff").text_size(10).font_bold()
            .child(([...space.name][0] ?? "?").toUpperCase()))
          .when(!compact, row => row.child(div().flex_1().min_w(0).truncate().child(space.name)))
          .when(!compact && Boolean(contextLabel), row => row.child(div().max_w(76).truncate()
            .text_size(11.5).text_color(colors.dim).child(contextLabel)))
          .when(!expanded && attention, row => row.child(div().size(5).flex_none().rounded(3).bg(colors[space.status]))));

      const sessionRows = expanded ? space.tabs.map(tab => {
        const agent = leadAgents.get(tab.id);
        const agentTitle = agent?.title?.trim();
        const label = tab.named ? tab.name : agentTitle || agent?.program.name || `Terminal ${tab.index}`;
        const projectSuffix = ` | ${space.name}`;
        const sessionTitle = label.length > projectSuffix.length && label.endsWith(projectSuffix)
          ? label.slice(0, -projectSuffix.length)
          : label;
        const selected = space.active && tab.active;
        const statusColor = colors[tab.status];
        const program = leadPanes.get(tab.id)?.program;
        const sessionIcon = program?.icon && !program.tint
          ? image(program.icon)
          : svg(program?.icon ?? "mods/workspace-chrome/terminal.svg").text_color(colors.muted);
        return {
          selected,
          element: h_flex().id(`session-${tab.id}`).h(26).flex_none()
            .ml(disclosureWidth + disclosureGap).px(rowPadding).gap(titleGap)
            .items_center().rounded(5).cursor_pointer()
            .bg(selected ? colors.selected : colors.chrome)
            .text_color(selected ? colors.foreground : colors.muted)
            .hover(style => style.bg(colors.hover))
            .tooltip(tab.status ? `${label} · ${tab.status}` : label)
            .on_click(() => run("tab.select", { id: tab.id }))
            .on_mouse_down("right", (_event, context) => {
              context.stop_propagation();
              openOverlay({ mod: "menu", kind: "popup", width: 200, props: { tab: "tab", target: { id: tab.id, space: space.id } } });
            })
            .child(h_flex().w(iconColumnWidth).flex_none().justify_center().child(sessionIcon.size(14)))
            .child(div().flex_1().min_w(0).truncate().child(sessionTitle))
            .when(Boolean(statusColor) && tab.status !== "idle", row => row.child(div().size(5).flex_none().rounded(3).bg(statusColor))),
        };
      }) : [];

      return [
        { selected: space.active && !expanded, element: spaceRow },
        ...sessionRows,
      ];
    });

    const selectedIndex = rows.findIndex(row => row.selected);
    if (selectedIndex !== this.revealedIndex) {
      this.revealedIndex = selectedIndex;
      if (selectedIndex >= 0) this.scroll.scroll_to_item(selectedIndex);
    }

    const header = h_flex().h(31).pl(16).pr(10).flex_none().gap(6).items_center()
      .justify_between().text_size(12.5).font_medium().text_color(colors.dim)
      .child(compact
        ? div().id("expand-sidebar").cursor_pointer().tooltip("Expand sidebar")
          .on_click(() => run("layout.resize", { id: "sidebar", px: shared("sidebar.width") ?? 268 }))
          .child("»")
        : div().child("Projects"))
      .child(h_flex().id("new-project").size(24).items_center().justify_center().rounded(5).cursor_pointer()
        .hover(style => style.bg(colors.hover)).tooltip("New space")
        .on_click(() => run("space.new")).child(svg("mods/workspace-chrome/plus.svg").size(13)));

    return v_flex().size_full().min_h(0).bg(colors.chrome).text_size(14)
      .child(header)
      .child(v_flex().id("project-session-list").flex_1().min_h(0).px(6).pb(8)
        .overflow_y_scrollbar().track_scroll(this.scroll)
        .children(rows.map(row => row.element)));
  }
}
