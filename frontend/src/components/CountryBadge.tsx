import React from 'react';
import { parseCountryFromName } from '../utils/country';

interface CountryBadgeProps {
  name: string;
  protocol?: string;
}

export const CountryBadge: React.FC<CountryBadgeProps> = ({ name, protocol }) => {
  const { code, label } = parseCountryFromName(name);
  const title = code ? (label ? `${label} (${code})` : code) : protocol?.toUpperCase() || 'Узел';

  if (code) {
    return (
      <span className="country-flag-wrap" title={title} aria-label={title}>
        <span className={`fi fi-${code.toLowerCase()} country-flag-svg`} />
      </span>
    );
  }

  const fallback = protocol ? protocol.slice(0, 2).toUpperCase() : '••';
  return (
    <span className="country-badge fallback" title={title} aria-label={title}>
      {fallback}
    </span>
  );
};
