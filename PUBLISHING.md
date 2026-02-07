# How to Publish This Module and Use It from the Terminal

This guide explains how to publish the Go boilerplate so that **anyone** (including you on another machine) can install it with one command and run `goboilerplate` directly from the terminal.

---

## What “published” means

- Your code lives on **GitHub** (or another Git host that Go can fetch from).
- Your **module path** in `go.mod` matches the repo URL, e.g. `github.com/yourusername/Goboilerplate`.
- Go’s tooling can **download** your module by that path, **build** it, and put the binary in a standard place so you can run it like any other command.

---

## Step 1: Use a publishable module path

The module path in `go.mod` must match where the code will live. For GitHub it’s usually:

```
github.com/YOUR_GITHUB_USERNAME/REPO_NAME
```

Example: if your repo is `https://github.com/manavpandya/Goboilerplate`, use:

- **Module path:** `github.com/manavpandya/Goboilerplate`
- **Imports in code:** every `goboilerplate/internal/...` becomes `github.com/manavpandya/Goboilerplate/internal/...`

This repo is already set up with the path `github.com/manavpandya/Goboilerplate` in `go.mod` and in all imports. If your GitHub username or repo name is different, do a find-replace: change `github.com/manavpandya/Goboilerplate` to `github.com/YOUR_USERNAME/YOUR_REPO` everywhere.

---

## Step 2: Push the repo to GitHub

1. Create a **new repository** on GitHub (e.g. `Goboilerplate`). Do not add a README or .gitignore if you already have them locally.
2. From your project folder:

   ```bash
   git remote add origin https://github.com/YOUR_USERNAME/Goboilerplate.git
   git branch -M main
   git push -u origin main
   ```

3. Make sure **all** code is pushed (including `templates/`), so `go install` can build the full module.

---

## Step 3: Tag a version (so `@latest` or `@v1.0.0` works)

Go install uses **versions**. A tag like `v1.0.0` makes your module installable as `@v1.0.0` or `@latest` (latest tag).

```bash
git tag v1.0.0
git push origin v1.0.0
```

After this, your module is **published**: Go can fetch it from GitHub.

---

## Step 4: Install from the terminal (you or anyone else)

Anyone with Go installed can run:

```bash
go install github.com/YOUR_USERNAME/Goboilerplate@latest
```

Replace `YOUR_USERNAME` and `Goboilerplate` with your real GitHub username and repo name.

**Example:**

```bash
go install github.com/manavpandya/Goboilerplate@latest
```

- Go **downloads** the module from GitHub.
- **Builds** it (compiles your code + embeds templates).
- Puts the binary in **`$HOME/go/bin`** (or `$GOPATH/bin`).
- The binary is named after the **last part of the module path**: `Goboilerplate` → executable name is **`Goboilerplate`** (on Windows: `Goboilerplate.exe`).

So the command they run from the terminal is the **binary name**, e.g.:

```bash
Goboilerplate
# or with flags:
Goboilerplate -name=my-app -backend=gin -frontend
```

If you want the command to be `goboilerplate` (lowercase), you have two options:

1. **Rename the repo** to `goboilerplate` on GitHub so the module path ends in `goboilerplate` → binary will be `goboilerplate`.
2. **Keep repo name** and add a note in the README: “Run `Goboilerplate` (capital G) after install.”

---

## Step 5: Make sure the binary is in your PATH

`go install` puts the binary in **`$HOME/go/bin`**. For “use it directly from the terminal” from any folder, that directory must be in your **PATH**.

**Check:**

```bash
ls $HOME/go/bin
# You should see Goboilerplate (or goboilerplate) here
```

**If the command is not found:**

- **Linux / macOS:** Add to your shell config (e.g. `~/.bashrc` or `~/.zshrc`):
  ```bash
  export PATH="$HOME/go/bin:$PATH"
  ```
  Then run `source ~/.zshrc` (or the file you edited).
- **Windows:** Add `%USERPROFILE%\go\bin` to your PATH in System Environment Variables.

After that, you can open a **new** terminal and run:

```bash
Goboilerplate
```

from any directory — no `./` or full path needed.

---

## How it works when published (flow)

1. **You:** Push code to GitHub, tag e.g. `v1.0.0`.
2. **User (or you on another laptop):** Runs:
   ```bash
   go install github.com/YOUR_USERNAME/Goboilerplate@latest
   ```
3. **Go:**
   - Resolves `@latest` to the latest tagged version (e.g. `v1.0.0`).
   - Fetches the module from GitHub (zip of the repo at that tag).
   - Runs `go build` for the current OS/architecture.
   - Writes the executable to `$HOME/go/bin/Goboilerplate` (name from the last part of the module path).
4. **User:** Runs `Goboilerplate` (or `Goboilerplate -name=my-app ...`) from any directory. The shell finds it in `$HOME/go/bin` because that’s in PATH.
5. **The binary:** Is self-contained (templates are embedded). No need to clone the repo or have a `templates/` folder next to it.

So: **publish = push to GitHub + tag;** **use from terminal = `go install ...` + have `$HOME/go/bin` in PATH + run the binary name.**

---

## Summary

| Step | What to do |
|------|------------|
| 1 | Ensure `go.mod` (and imports) use the real repo path, e.g. `github.com/you/Goboilerplate`. |
| 2 | Push the repo to GitHub. |
| 3 | Tag a version: `git tag v1.0.0 && git push origin v1.0.0`. |
| 4 | Install: `go install github.com/you/Goboilerplate@latest`. |
| 5 | Add `$HOME/go/bin` to PATH if needed, then run `Goboilerplate` (or whatever the binary is named) from the terminal. |

After that, yes — you (and others) can use it **directly from the terminal** from any directory, just like a global CLI tool.
