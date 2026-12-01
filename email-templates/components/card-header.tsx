import { Heading } from 'react-email';
import { colors, fonts } from './theme';

interface CardHeaderProps {
	title: string;
}

export default function CardHeader({ title }: CardHeaderProps) {
	return (
		<Heading as="h1" style={titleStyle}>
			{title}
		</Heading>
	);
}

const titleStyle = {
	margin: '0 0 16px 0',
	// Plora change, see CHANGES.md ("DM Sans font"): DM Sans, weight 700 (upstream: Gloock, weight 400)
	fontFamily: fonts.heading,
	fontSize: '26px',
	lineHeight: '32px',
	fontWeight: 700,
	letterSpacing: '-0.01em',
	color: colors.foreground
};
