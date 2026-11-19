local base = import 'devcontainer.json';
local personal = import '../personal/devcontainer.personal.json';

local mergePatchExt = import './mergePatchExt.libsonnet';

mergePatchExt(base, personal, ["customizations.vscode.extensions"])
