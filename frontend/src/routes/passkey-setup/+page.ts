// Plora change, see CHANGES.md ("Optional passkey setup after a login code")
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url }) => {
	return {
		redirect: url.searchParams.get('redirect') || '/settings'
	};
};
