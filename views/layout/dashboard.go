package layout

import (
	"fmt"
	"io"
	"os"
)

func RenderDashboard(w io.Writer, title string, bodyContent string) error {
	cssBytes, err := os.ReadFile("static/css/style.css")
	if err != nil {
		cssBytes, _ = os.ReadFile("../../static/css/style.css") // check parent directory just in case
	}
	cssStr := string(cssBytes)

	page := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>%s — ALD Prompt</title>
  <script src="https://unpkg.com/htmx.org@1.9.12"></script>
  <script defer src="https://cdn.jsdelivr.net/npm/alpinejs@3.x.x/dist/cdn.min.js"></script>
  <style>%s [x-cloak] { display: none !important; }</style>
</head>
<body class="bg-gray-50 min-h-screen" hx-boost="true" hx-indicator="#loading">
  <div class="flex">
    %s
    <main class="flex-1 ml-64 p-8">%s</main>
  </div>
  <div id="loading" class="htmx-indicator fixed top-0 left-0 w-full h-1 bg-indigo-600 z-50"></div>
  <div id="toast" x-data="{show:false,message:''}" x-init="document.body.addEventListener('showToast',e=>{message=e.detail?.message||'Done!';show=true;setTimeout(()=>show=false,3000)})" x-show="show" x-transition x-cloak class="fixed bottom-4 right-4 bg-gray-800 text-white px-6 py-3 rounded-lg shadow-lg z-50"><span x-text="message"></span></div>
</body>
</html>`, title, cssStr, sidebarHTML(), bodyContent)

	_, err = io.WriteString(w, page)
	return err
}

func sidebarHTML() string {
	return `<aside class="fixed top-0 left-0 w-64 h-screen bg-white border-r border-gray-200 overflow-y-auto z-40">
  <div class="p-6">
    <a href="/" class="text-xl font-bold text-indigo-600">ALD Prompt</a>
    <p class="text-sm text-gray-500 mt-1">Prompt Manager</p>
  </div>
  <nav class="px-4 space-y-1">
    <a href="/" class="flex items-center px-3 py-2 rounded-lg text-sm font-medium bg-indigo-50 text-indigo-700">
      <svg class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"/></svg>
      All Prompts
    </a>
    <a href="/categories" class="flex items-center px-3 py-2 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-100">
      <svg class="w-5 h-5 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A2 2 0 013 12V7a4 4 0 014-4z"/></svg>
      Categories
    </a>
  </nav>
</aside>`
}