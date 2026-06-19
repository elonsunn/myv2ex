import { avatarColor } from '../lib/format';

interface AvatarProps {
  name: string;
  src?: string;
  size?: 'sm' | 'lg';
}

// Shows the user's avatar image, or a colored initial when there's no image.
export function Avatar({ name, src, size }: AvatarProps) {
  const cls = `avatar${size ? ` ${size}` : ''}`;
  if (src) {
    return <img className={cls} src={src} alt={name} />;
  }
  return (
    <span className={cls} style={{ background: avatarColor(name) }}>
      {name.charAt(0).toUpperCase()}
    </span>
  );
}
