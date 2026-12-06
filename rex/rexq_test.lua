-- Run with: lua rex/rexq_test.lua
local action, blocks, view, moves, closed, created = nil, {}, nil, {}, {}, 0
local failClose = false
rex = {
  action = function(a) action = a.run end,
  bind = function() end,
  call = function(method, args)
    assert(method == "block.close")
	if failClose then return nil, "close failed" end
    closed[#closed + 1] = args.block_id
    return {}
  end,
  session = {
    view = function() return view end,
    list_blocks = function() return { blocks = blocks } end,
    new_layer = function(args)
      created = created + 1
      assert(args.window_id == "window" and args.bounds[3] == 0.88)
      return { block_ids = { "created" .. created } }
    end,
    new_block = function() created = created + 1; return { block_id = "created" .. created } end,
    move_block = function(args) moves[#moves + 1] = args; return {} end,
    float_block = function() return {} end,
    focus_block = function() return {} end,
    detach_block = function() return {} end,
  },
}
local module = dofile("rex/rexq.lua")
module.setup{ key = false }
local function setview(kind, panes)
  view = { active_window_id = "window", windows = { { window_id = "window", layers = {
    { kind = kind, blocks = panes },
  } } } }
end
setview("floating", { { block_id = "other" } })
action{ session_id = "session" }
assert(created == 1 and #moves == 0) -- the panel starts in its own layer
blocks = { { block_id = "created1", label = "Agent questions", placement = "detached" } }
action{ session_id = "session" }
assert(created == 2 and moves[1].block_id == "created1" and moves[1].anchor_block_id == "created2")
assert(closed[1] == "created2") -- only the temporary anchor is closed
-- A failed move closes the temporary block and leaves the tracker intact.
local move = rex.session.move_block
rex.session.move_block = function() return nil, "move failed" end
assert(not pcall(action, { session_id = "session" }))
assert(closed[2] == "created3")
rex.session.move_block = move
setview("floating", {})
assert(not pcall(action, { session_id = "session" }))
assert(created == 3) -- no orphan when there is no usable pane
setview("tiled", { { block_id = "other" } })
action{ session_id = "session" }
assert(moves[2].block_id == "created1" and moves[2].anchor_block_id == "other")
-- If closing the temporary shell fails, retry just that ID next time.
setview("floating", { { block_id = "other" } })
failClose = true
assert(not pcall(action, { session_id = "session" }))
assert(created == 4)
blocks = {
  { block_id = "created1", label = "Agent questions", placement = "placed", window_id = "window" },
  { block_id = "created4", label = "rexq temporary", placement = "placed", window_id = "window" },
  { block_id = "other", placement = "placed", window_id = "window" },
}
failClose = false
action{ session_id = "session" }
assert(closed[#closed] == "created4" and created == 4)
print("rexq toggle tests passed")
