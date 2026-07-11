package web

import (
	"aldprompt/internal/models"
	"aldprompt/internal/repository"
	"aldprompt/internal/service"
	"aldprompt/views/layout"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type DashboardHandler struct {
	repo *repository.Repository
}

func NewDashboardHandler(repo *repository.Repository) *DashboardHandler {
	return &DashboardHandler{repo: repo}
}

func (h *DashboardHandler) Index(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	prompts, _ := h.repo.ListPrompts()
	categories, _ := h.repo.ListCategories()

	if q != "" {
		var filtered []models.Prompt
		for _, p := range prompts {
			if strings.Contains(strings.ToLower(p.Title), strings.ToLower(q)) ||
				strings.Contains(strings.ToLower(p.Content), strings.ToLower(q)) {
				filtered = append(filtered, p)
			}
		}
		prompts = filtered
	}

	var sb strings.Builder
	sb.WriteString(`<div class="flex items-center justify-between mb-8">
		<h1 class="text-2xl font-bold text-gray-900">All Prompts</h1>
		<a href="/prompts/new" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700">New Prompt</a>
	</div>
	<div class="grid gap-4">`)

	if len(prompts) == 0 {
		sb.WriteString(`<p class="text-gray-500">No prompts found. Create your first prompt!</p>`)
	} else {
		for _, p := range prompts {
			sb.WriteString(`<div id="prompt-`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="bg-white rounded-lg border border-gray-200 p-6 hover:shadow-md transition-shadow">
				<div class="flex items-start justify-between">
					<div class="flex-1 min-w-0">
						<h3 class="text-lg font-semibold text-gray-900"><a href="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="hover:text-indigo-600">`)
			sb.WriteString(template.HTMLEscapeString(p.Title))
			sb.WriteString(`</a></h3>
						<p class="mt-1 text-sm text-gray-600 line-clamp-2">`)
			content := p.Content
			if len(content) > 150 {
				content = content[:150] + "..."
			}
			sb.WriteString(template.HTMLEscapeString(content))
			sb.WriteString(`</p>`)
			if p.Category != nil {
				sb.WriteString(`<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium mt-2" style="background-color:`)
				sb.WriteString(p.Category.Color)
				sb.WriteString(`20;color:`)
				sb.WriteString(p.Category.Color)
				sb.WriteString(`">`)
				sb.WriteString(template.HTMLEscapeString(p.Category.Icon))
				sb.WriteString(" ")
				sb.WriteString(template.HTMLEscapeString(p.Category.Name))
				sb.WriteString(`</span>`)
			}
			sb.WriteString(`</div>
				<div class="flex items-center space-x-2 mt-2">
					<a href="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="text-sm text-indigo-600 hover:text-indigo-800">View</a>
					<button hx-delete="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" hx-confirm="Delete this prompt?" hx-target="#prompt-`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" hx-swap="outerHTML" class="text-sm text-red-500 hover:text-red-700">Delete</button>
				</div>
			</div>`)
		}
	}
	sb.WriteString(`</div>`)

	body := sb.String()
	_ = categories
	_ = q
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout.RenderDashboard(w, "All Prompts", body)
}

func (h *DashboardHandler) ViewPrompt(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	prompt, err := h.repo.GetPrompt(id)
	if err != nil {
		http.Error(w, "Prompt not found", http.StatusNotFound)
		return
	}

	params := service.ExtractParams(prompt.Content)
	categories, _ := h.repo.ListCategories()

	var sb strings.Builder
	sb.WriteString(`<div class="flex items-center justify-between mb-8">
		<div>
			<a href="/" class="text-sm text-indigo-600 hover:text-indigo-800 mb-2 inline-block">&larr; Back</a>
			<h1 class="text-2xl font-bold text-gray-900">`)
	sb.WriteString(template.HTMLEscapeString(prompt.Title))
	sb.WriteString(`</h1>
		</div>
		<div class="flex space-x-2">
			<a href="/prompts/`)
	sb.WriteString(strconv.FormatInt(prompt.ID, 10))
	sb.WriteString(`/edit" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700">Edit</a>
		</div>
	</div>
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
		<div class="bg-white rounded-lg border border-gray-200 p-6">
			<h3 class="text-lg font-semibold text-gray-900 mb-4">Template</h3>
			<pre class="whitespace-pre-wrap text-sm text-gray-700 bg-gray-50 p-4 rounded-lg">`)
	sb.WriteString(template.HTMLEscapeString(prompt.Content))
	sb.WriteString(`</pre>`)
	if prompt.Category != nil {
		sb.WriteString(`<p class="mt-4 text-sm text-gray-500">Category: <span style="color:`)
		sb.WriteString(prompt.Category.Color)
		sb.WriteString(`">`)
		sb.WriteString(template.HTMLEscapeString(prompt.Category.Icon))
		sb.WriteString(" ")
		sb.WriteString(template.HTMLEscapeString(prompt.Category.Name))
		sb.WriteString(`</span></p>`)
	}
	sb.WriteString(`</div>`)
	sb.WriteString(`</div>`)
	sb.WriteString(`<div class="bg-white rounded-lg border border-gray-200 p-6"
			 x-data="promptForm('`)
	sb.WriteString(template.JSEscapeString(prompt.Content))
	sb.WriteString(`')">
			<h3 class="text-lg font-semibold text-gray-900 mb-4">Parameters</h3>`)
	if len(params) == 0 {
		sb.WriteString(`<p class="text-sm text-gray-500">No parameters found.</p>`)
	} else {
		sb.WriteString(`<div class="space-y-4 mb-6">`)
		for _, p := range params {
			sb.WriteString(`<div>
				<label class="block text-sm font-medium text-gray-700 mb-1">`)
			sb.WriteString(template.HTMLEscapeString(p))
			sb.WriteString(`</label>
				<input type="text" x-model="values['`)
			sb.WriteString(template.JSEscapeString(p))
			sb.WriteString(`']" x-on:input="updatePreview()" placeholder="Enter `)
			sb.WriteString(template.HTMLEscapeString(p))
			sb.WriteString(`" class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"/>
			</div>`)
		}
		sb.WriteString(`</div>
			<h3 class="text-lg font-semibold text-gray-900 mb-2">Live Preview</h3>
			<textarea x-model="preview" readonly class="w-full h-40 p-3 border border-gray-300 rounded-lg bg-gray-50 text-sm font-mono resize-y"></textarea>
			<button @click="copyToClipboard()" class="mt-3 inline-flex items-center px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700 transition-colors">
				<span x-text="copied ? 'Copied!' : 'Copy to Clipboard'"></span>
			</button>`)
	}
	sb.WriteString(`</div>`)
	</div>
	<script>
		function promptForm(template) {
			const paramMatches = [...template.matchAll(/\\{\\{([^}]+)\\}\\}/g)];
			const seen = new Set();
			const values = {};
			for (const m of paramMatches) {
				const name = m[1].trim();
				if (!seen.has(name)) { seen.add(name); values[name] = ''; }
			}
			return {
				values, preview: template, copied: false,
				updatePreview() {
					let result = template;
					for (const [key, val] of Object.entries(this.values)) {
						const re = new RegExp('\\{\\{\\s*' + key.replace(/[.*+?^\${}()|[\\]\\\\]/g, '\\$&') + '\\s*\\}\\}', 'g');
						result = result.replace(re, val || '{{' + key + '}}');
					}
					this.preview = result;
				},
				async copyToClipboard() {
					try { await navigator.clipboard.writeText(this.preview); this.copied = true; setTimeout(() => this.copied = false, 2000); }
					catch(e) { alert('Failed to copy'); }
				}
			};
		}
	</script>`)

	body := sb.String()
	_ = categories
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout.RenderDashboard(w, template.HTMLEscapeString(prompt.Title), body)
}

func (h *DashboardHandler) PromptNew(w http.ResponseWriter, r *http.Request) {
	categories, _ := h.repo.ListCategories()

	var sb strings.Builder
	sb.WriteString(`<div class="mb-8">
		<a href="/" class="text-sm text-indigo-600 hover:text-indigo-800">&larr; Back to prompts</a>
		<h1 class="text-2xl font-bold text-gray-900 mt-2">New Prompt</h1>
	</div>
	<div class="bg-white rounded-lg border border-gray-200 p-6">
		<form hx-post="/prompts" hx-target="body" hx-swap="none">
			<div class="space-y-6">
				<div>
					<label for="title" class="block text-sm font-medium text-gray-700">Title</label>
					<input type="text" id="title" name="title" required class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-indigo-500 focus:border-indigo-500"/>
				</div>
				<div>
					<label for="category_id" class="block text-sm font-medium text-gray-700">Category</label>
					<select id="category_id" name="category_id" class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg">
						<option value="">No category</option>`)
	for _, cat := range categories {
		sb.WriteString(`<option value="`)
		sb.WriteString(strconv.FormatInt(cat.ID, 10))
		sb.WriteString(`">`)
		sb.WriteString(template.HTMLEscapeString(cat.Icon))
		sb.WriteString(" ")
		sb.WriteString(template.HTMLEscapeString(cat.Name))
		sb.WriteString(`</option>`)
	}
	sb.WriteString(`</select>
				</div>
				<div>
					<label for="content" class="block text-sm font-medium text-gray-700">Prompt Template</label>
					<p class="text-xs text-gray-500 mb-1">Use {{parameter_name}} for dynamic values.</p>
					<textarea id="content" name="content" rows="8" required class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg font-mono text-sm"></textarea>
				</div>
				<div class="flex items-center justify-end space-x-3">
					<a href="/" class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900">Cancel</a>
					<button type="submit" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700 transition-colors">Create Prompt</button>
				</div>
			</div>
		</form>
	</div>`)

	body := sb.String()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout.RenderDashboard(w, "New Prompt", body)
}

func (h *DashboardHandler) PromptEdit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	prompt, err := h.repo.GetPrompt(id)
	if err != nil {
		http.Error(w, "Prompt not found", http.StatusNotFound)
		return
	}
	categories, _ := h.repo.ListCategories()

	var sb strings.Builder
	sb.WriteString(`<div class="mb-8">
		<a href="/prompts/`)
	sb.WriteString(strconv.FormatInt(prompt.ID, 10))
	sb.WriteString(`" class="text-sm text-indigo-600 hover:text-indigo-800">&larr; Back</a>
		<h1 class="text-2xl font-bold text-gray-900 mt-2">Edit Prompt</h1>
	</div>
	<div class="bg-white rounded-lg border border-gray-200 p-6">
		<form hx-put="/prompts/`)
	sb.WriteString(strconv.FormatInt(prompt.ID, 10))
	sb.WriteString(`" hx-target="body" hx-swap="none">
			<div class="space-y-6">
				<div>
					<label for="title" class="block text-sm font-medium text-gray-700">Title</label>
					<input type="text" id="title" name="title" value="`)
	sb.WriteString(template.HTMLEscapeString(prompt.Title))
	sb.WriteString(`" required class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-indigo-500 focus:border-indigo-500"/>
				</div>
				<div>
					<label for="category_id" class="block text-sm font-medium text-gray-700">Category</label>
					<select id="category_id" name="category_id" class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg">`)
	sb.WriteString(`<option value="">No category</option>`)
	for _, cat := range categories {
		selected := ""
		if prompt.CategoryID == cat.ID {
			selected = " selected"
		}
		sb.WriteString(`<option value="`)
		sb.WriteString(strconv.FormatInt(cat.ID, 10))
		sb.WriteString(`"`)
		sb.WriteString(selected)
		sb.WriteString(`>`)
		sb.WriteString(template.HTMLEscapeString(cat.Icon))
		sb.WriteString(" ")
		sb.WriteString(template.HTMLEscapeString(cat.Name))
		sb.WriteString(`</option>`)
	}
	sb.WriteString(`</select>
				</div>
				<div>
					<label for="content" class="block text-sm font-medium text-gray-700">Prompt Template</label>
					<p class="text-xs text-gray-500 mb-1">Use {{parameter_name}} for dynamic values.</p>
					<textarea id="content" name="content" rows="8" required class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-lg font-mono text-sm">`)
	sb.WriteString(template.HTMLEscapeString(prompt.Content))
	sb.WriteString(`</textarea>
				</div>
				<div class="flex items-center justify-end space-x-3">
					<a href="/prompts/`)
	sb.WriteString(strconv.FormatInt(prompt.ID, 10))
	sb.WriteString(`" class="px-4 py-2 text-sm font-medium text-gray-700 hover:text-gray-900">Cancel</a>
					<button type="submit" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700 transition-colors">Update Prompt</button>
				</div>
			</div>
		</form>
	</div>`)

	body := sb.String()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout.RenderDashboard(w, "Edit Prompt", body)
}

func (h *DashboardHandler) Categories(w http.ResponseWriter, r *http.Request) {
	cats, _ := h.repo.ListCategories()

	var sb strings.Builder
	sb.WriteString(`<div class="flex items-center justify-between mb-8">
		<h1 class="text-2xl font-bold text-gray-900">Categories</h1>
		<button onclick="document.getElementById('cat-form').classList.toggle('hidden')" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700">New Category</button>
	</div>
	<div id="cat-form" class="hidden bg-white rounded-lg border border-gray-200 p-6 mb-6">
		<form hx-post="/categories" hx-target="#cat-list" hx-swap="innerHTML" class="space-y-4">
			<div class="grid grid-cols-3 gap-4">
				<input type="text" name="name" placeholder="Category name" required class="px-3 py-2 border border-gray-300 rounded-lg"/>
				<input type="color" name="color" value="#6366f1" class="h-10 px-1 border border-gray-300 rounded-lg"/>
				<input type="text" name="icon" value="📁" maxlength="2" class="px-3 py-2 border border-gray-300 rounded-lg text-lg"/>
			</div>
			<button type="submit" class="px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700">Create</button>
		</form>
	</div>
	<div id="cat-list" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">`)

	if len(cats) == 0 {
		sb.WriteString(`<p class="text-gray-500">No categories yet.</p>`)
	} else {
		for _, c := range cats {
			sb.WriteString(`<div id="cat-`)
			sb.WriteString(strconv.FormatInt(c.ID, 10))
			sb.WriteString(`" class="bg-white rounded-lg border border-gray-200 p-4">
				<div class="flex items-center justify-between">
					<div class="flex items-center space-x-2">
						<span class="text-xl">`)
			sb.WriteString(template.HTMLEscapeString(c.Icon))
			sb.WriteString(`</span>
						<span class="font-medium text-gray-900">`)
			sb.WriteString(template.HTMLEscapeString(c.Name))
			sb.WriteString(`</span>
					</div>
					<span class="w-4 h-4 rounded-full" style="background-color:`)
			sb.WriteString(c.Color)
			sb.WriteString(`"></span>
				</div>
				<div class="flex space-x-2 mt-3">
					<a href="/prompts?cat=`)
			sb.WriteString(strconv.FormatInt(c.ID, 10))
			sb.WriteString(`" class="text-sm text-indigo-600 hover:text-indigo-800">View prompts</a>
					<button hx-delete="/categories/`)
			sb.WriteString(strconv.FormatInt(c.ID, 10))
			sb.WriteString(`" hx-confirm="Delete this category?" hx-target="#cat-`)
			sb.WriteString(strconv.FormatInt(c.ID, 10))
			sb.WriteString(`" hx-swap="outerHTML" class="text-sm text-red-500 hover:text-red-700">Delete</button>
				</div>
			</div>`)
		}
	}
	sb.WriteString(`</div>`)

	body := sb.String()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout.RenderDashboard(w, "Categories", body)
}

func (h *DashboardHandler) SearchPrompt(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	prompts, _ := h.repo.ListPrompts()

	var filtered []models.Prompt
	if q != "" {
		for _, p := range prompts {
			if strings.Contains(strings.ToLower(p.Title), strings.ToLower(q)) ||
				strings.Contains(strings.ToLower(p.Content), strings.ToLower(q)) {
				filtered = append(filtered, p)
			}
		}
	}

	var sb strings.Builder
	if len(filtered) == 0 {
		sb.WriteString(`<p class="text-gray-500 text-sm">No prompts match your search.</p>`)
	} else {
		for _, p := range filtered {
			sb.WriteString(`<div id="prompt-`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="bg-white rounded-lg border border-gray-200 p-6 hover:shadow-md transition-shadow">
				<div class="flex items-start justify-between">
					<div class="flex-1 min-w-0">
						<h3 class="text-lg font-semibold text-gray-900"><a href="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="hover:text-indigo-600">`)
			sb.WriteString(template.HTMLEscapeString(p.Title))
			sb.WriteString(`</a></h3>
						<p class="mt-1 text-sm text-gray-600 line-clamp-2">`)
			content := p.Content
			if len(content) > 150 {
				content = content[:150] + "..."
			}
			sb.WriteString(template.HTMLEscapeString(content))
			sb.WriteString(`</p>`)
			if p.Category != nil {
				sb.WriteString(`<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium mt-2" style="background-color:`)
				sb.WriteString(p.Category.Color)
				sb.WriteString(`20;color:`)
				sb.WriteString(p.Category.Color)
				sb.WriteString(`">`)
				sb.WriteString(template.HTMLEscapeString(p.Category.Icon))
				sb.WriteString(" ")
				sb.WriteString(template.HTMLEscapeString(p.Category.Name))
				sb.WriteString(`</span>`)
			}
			sb.WriteString(`</div>
				<div class="flex items-center space-x-2 mt-2">
					<a href="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" class="text-sm text-indigo-600 hover:text-indigo-800">View</a>
					<button hx-delete="/prompts/`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" hx-confirm="Delete?" hx-target="#prompt-`)
			sb.WriteString(strconv.FormatInt(p.ID, 10))
			sb.WriteString(`" hx-swap="outerHTML" class="text-sm text-red-500 hover:text-red-700">Delete</button>
				</div>
			</div>`)
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(sb.String()))
}
