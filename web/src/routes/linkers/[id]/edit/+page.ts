export const prerender = false;

export async function load({ params, parent, depends }) {
	depends('app:linkers');
	const parentData = await parent();
	const id = params.id ?? '';
	if (parentData.linkersError) {
		return { linker: null, loadError: parentData.linkersError };
	}
	const linker = parentData.linkers.find((item) => item.id === id) ?? null;
	return {
		linker,
		loadError: linker ? null : 'Linker 不存在'
	};
}
