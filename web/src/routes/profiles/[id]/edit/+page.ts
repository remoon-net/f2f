export const prerender = false;

export async function load({ params, parent, depends }) {
	depends('app:profiles');
	const parentData = await parent();
	const id = params.id ?? '';
	if (parentData.profilesError) {
		return {
			profile: null,
			loadError: parentData.profilesError,
			services: parentData.services,
			servicesError: parentData.servicesError
		};
	}
	const profile = parentData.profiles.find((item) => item.id === id) ?? null;
	return {
		profile,
		loadError: profile ? null : '策略方案不存在',
		services: parentData.services,
		servicesError: parentData.servicesError
	};
}
