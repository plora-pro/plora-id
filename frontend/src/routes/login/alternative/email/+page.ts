// Plora change, see CHANGES.md ("Email-first login"): the email form is on the sign-in page itself,
// so this upstream page only forwards there, keeping ?redirect=
import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url }) => {
	redirect(307, '/login' + url.search);
};
