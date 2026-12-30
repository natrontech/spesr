<script lang="ts">
	import * as Avatar from '#lib/components/ui/avatar/index.ts';
	import { profilePicture } from '#lib/profile-pictures.ts';
	import { initials } from '#lib/utils/format.ts';

	interface Props {
		user: { name: string; objectId: string };
		class?: string;
	}

	let { user, class: className }: Props = $props();
</script>

<!-- The initials show until the picture is there, and stay for people without one -->
<Avatar.Root class={className}>
	{#await profilePicture(user.objectId) then picture}
		<Avatar.Image src={picture} alt="" />
	{/await}
	<Avatar.Fallback>{initials(user.name)}</Avatar.Fallback>
</Avatar.Root>
