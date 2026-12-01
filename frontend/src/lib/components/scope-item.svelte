<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import Checkbox from '#lib/components/ui/checkbox/checkbox.svelte';
	import * as Item from '#lib/components/ui/item/index.js';
	import { cn } from '#lib/utils/style.js';
	import type { LucideIcon } from '@lucide/svelte';

	interface Props {
		icon: LucideIcon;
		name: string;
		description: string;
		selected?: boolean;
		// Plora change, see CHANGES.md ("Required consent scopes per client")
		required?: boolean;
		onSelectedChange?: (selected: boolean) => void;
	}

	let { icon, name, description, selected = true, required = false, onSelectedChange }: Props = $props();

	const SvelteComponent = $derived(icon);
</script>

{#snippet content()}
	<Item.Media class="bg-muted h-full !translate-y-0 !self-center rounded-lg p-2">
		<SvelteComponent class="size-5" />
	</Item.Media>
	<Item.Content class="text-start">
		<Item.Title class="font-semibold">
            {name}
            <!-- Plora change, see CHANGES.md ("Required consent scopes per client") -->
            {#if required}
                <span class="text-muted-foreground ml-2 text-xs font-normal">{m.scope_required()}</span>
            {/if}
        </Item.Title>
		<Item.Description>{description}</Item.Description>
	</Item.Content>
{/snippet}

{#if onSelectedChange}
	<!-- The whole row is a label so clicking anywhere on it toggles the scope -->
	<Item.Root class="px-0 py-1.5">
		{#snippet child({ props })}
			<label
				{...props}
				class={cn(props.class as string, required ? 'cursor-default' : 'cursor-pointer', !selected && 'opacity-60')}
				data-testid="scope-item"
			>
				{@render content()}
				<Item.Actions>
					<Checkbox
						aria-label={name}
						checked={required || selected}
						disabled={required}
						onCheckedChange={(checked: boolean) => {
                            if (!required) onSelectedChange(checked);
                        }}
					/>
				</Item.Actions>
			</label>
		{/snippet}
	</Item.Root>
{:else}
	<Item.Root class="px-0 py-1.5">
		{@render content()}
	</Item.Root>
{/if}
