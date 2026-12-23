-- "rexreview install" wrote this file. To remove it, run "rexreview uninstall".
--
-- These are your settings of rexreview. For help, see the user guide:
-- https://github.com/dimasorik/rexreview/blob/master/.doc/user.md#12-change-the-settings
-- To change a setting, edit it, then run "rex config reload".
-- rexreview does not change this file. The action is in rexreview_toggle.lua.
local settings = {
  -- key = "shift+cmd+r", -- the key of the toggle, or false for none
  -- placement = "split", -- split, zoomed, tab, or overlay
  -- direction = "right", -- of the split: right or down
  -- layout = "unified", -- or split
  -- diff_editor = "vimdiff {old} {new}", -- for E, if your editor has no diff mode
  -- editor_placement = "right", -- where e opens a terminal editor: right, down, or float
}

-- rexreview_toggle.lua has the toggle action, and rexreview writes it. If it
-- fails, the rest of Rex's config still loads, and the key shows why.
local ok, err = pcall(function() require("rexreview_toggle")(settings) end)
if not ok then
  rex.action{ name = "rexreview_toggle", title = "Toggle rexreview",
    run = function() error("rexreview: " .. tostring(err), 0) end }
  local key = type(settings) == "table" and settings.key
  if key == nil then key = "shift+cmd+r" end
  if key then rex.bind(key, "rexreview_toggle") end
end
