// Rendering shards again on request (design of add-shard-refresh): the
// page's registry of live shard instances, by name, which x.refresh() in a
// handler and the X-Templstack-Refresh header of a procedure's answer reach.

/**
 * instances maps a page's shard state map (ctx.shards, one per start, shared
 * by every owner of the page) to name -> the set of its live instances'
 * refresh functions. A page reached by navigation in place has a new map, so
 * it starts with no instance but its own.
 */
const instances = new WeakMap();

const instancesOf = (ctx, name) => {
  let byName = instances.get(ctx.shards);
  if (byName === undefined) instances.set(ctx.shards, (byName = new Map()));
  let set = byName.get(name);
  if (set === undefined) byName.set(name, (set = new Set()));
  return set;
};

/**
 * joinShard records refresh, the request function of one bound instance of
 * shard name, until ctx's owner, the instance's, is released: instances of
 * content a render replaced leave, their successors join.
 */
export const joinShard = (ctx, name, refresh) => {
  const set = instancesOf(ctx, name);
  set.add(refresh);
  ctx.owner.onDispose(() => set.delete(refresh));
};

/**
 * refreshShards renders every live instance of each named shard on the page
 * of ctx again. A name without an instance is ignored.
 */
export const refreshShards = (ctx, names) => {
  const byName = instances.get(ctx.shards);
  if (byName === undefined) return;
  for (const name of names) {
    for (const refresh of [...(byName.get(name) ?? [])]) refresh();
  }
};

/**
 * refreshHeader names the shards a procedure made stale, joined by ",".
 */
const refreshHeader = "X-Templstack-Refresh";

/**
 * refreshNames returns the shard names a procedure's answer carries, none
 * when it has no header. Each is trimmed: a second header field, added by a
 * proxy or the application, is joined with ", ".
 */
export const refreshNames = (response) =>
  (response.headers.get(refreshHeader) ?? "")
    .split(",")
    .map((name) => name.trim())
    .filter((name) => name !== "");

/**
 * refreshesPage reports whether a procedure's or a form's answer asks for a
 * refresh of the page (cx.RefreshPage), which renders every shard anew.
 */
export const refreshesPage = (response) => response.headers.get("X-Templstack-Refresh-Page") === "1";
