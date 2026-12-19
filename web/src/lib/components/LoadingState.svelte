<script lang="ts">
	let { label = '加载中…' }: { label?: string } = $props();
</script>

<div class="flex items-center justify-center gap-3 py-12 text-sm text-slate-400" role="status">
	<span
		class="h-4 w-4 animate-spin rounded-full border-2 border-slate-600 border-t-sky-400"
		aria-hidden="true"
	></span>
	{label}
</div>
