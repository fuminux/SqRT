export interface CountryInfo {
  code: string; // ISO-2 e.g. "PL", "RU", "DE"
  cleanName: string; // Display name with raw regional-indicator glyphs stripped
  label?: string;
}

const KEYWORD_TO_CODE: [RegExp, string, string][] = [
  [/\b(russia|ru|moscow|spb|petersburg)\b|россия|рф|москва|питер|петербург/i, 'RU', 'Россия'],
  [/\b(poland|pl|warsaw|krakow|gdansk)\b|польша|варшава/i, 'PL', 'Польша'],
  [/\b(germany|de|frankfurt|berlin|munich|nuremberg|falkenstein)\b|германия|франкфурт|берлин/i, 'DE', 'Германия'],
  [/\b(netherlands|holland|nl|amsterdam|rotterdam)\b|нидерланд|голландия|амстердам/i, 'NL', 'Нидерланды'],
  [/\b(finland|fi|helsinki)\b|финляндия|хельсинки/i, 'FI', 'Финляндия'],
  [/\b(usa|us|united states|america|new york|los angeles|dallas|miami|ashburn|seattle|chicago)\b|сша|америка/i, 'US', 'США'],
  [/\b(uk|gb|britain|england|london|manchester)\b|великобритания|англия|лондон/i, 'GB', 'Великобритания'],
  [/\b(france|fr|paris|marseille|strasbourg)\b|франция|париж/i, 'FR', 'Франция'],
  [/\b(sweden|se|stockholm)\b|швеция|стокгольм/i, 'SE', 'Швеция'],
  [/\b(switzerland|ch|zurich|geneva)\b|швейцария|цюрих/i, 'CH', 'Швейцария'],
  [/\b(turkey|tr|istanbul|ankara|izmir)\b|турция|стамбул/i, 'TR', 'Турция'],
  [/\b(uae|ae|dubai|abu dhabi)\b|оаэ|дубай|эмираты/i, 'AE', 'ОАЭ'],
  [/\b(egypt|eg|cairo)\b|египет|каир/i, 'EG', 'Египет'],
  [/\b(spain|es|madrid|barcelona)\b|испания|мадрид|барселона/i, 'ES', 'Испания'],
  [/\b(india|in|mumbai|delhi|bangalore)\b|индия|мумбаи/i, 'IN', 'Индия'],
  [/\b(korea|kr|seoul)\b|корея|сеул/i, 'KR', 'Южная Корея'],
  [/\b(thailand|th|bangkok)\b|таиланд|бангкок/i, 'TH', 'Таиланд'],
  [/\b(hong kong|hk)\b|гонконг/i, 'HK', 'Гонконг'],
  [/\b(canada|ca|toronto|montreal|vancouver)\b|канада|торонто/i, 'CA', 'Канада'],
  [/\b(japan|jp|tokyo|osaka)\b|япония|токио/i, 'JP', 'Япония'],
  [/\b(singapore|sg)\b|сингапур/i, 'SG', 'Сингапур'],
  [/\b(latvia|lv|riga)\b|латвия|рига/i, 'LV', 'Латвия'],
  [/\b(estonia|ee|tallinn)\b|эстония|таллин/i, 'EE', 'Эстония'],
  [/\b(lithuania|lt|vilnius)\b|литва|вильнюс/i, 'LT', 'Литва'],
  [/\b(ukraine|ua|kyiv|kiev)\b|украина|киев/i, 'UA', 'Украина'],
  [/\b(kazakhstan|kz|almaty|astana)\b|казахстан|алматы|астана/i, 'KZ', 'Казахстан'],
  [/\b(belarus|by|minsk)\b|беларусь|минск/i, 'BY', 'Беларусь'],
  [/\b(georgia|ge|tbilisi)\b|грузия|тбилиси/i, 'GE', 'Грузия'],
  [/\b(armenia|am|yerevan)\b|армения|ереван/i, 'AM', 'Армения'],
  [/\b(austria|at|vienna)\b|австрия|вена/i, 'AT', 'Австрия'],
  [/\b(italy|it|milan|rome)\b|италия|милан|рим/i, 'IT', 'Италия'],
  [/\b(czech|cz|prague)\b|чехия|прага/i, 'CZ', 'Чехия'],
  [/\b(norway|no|oslo)\b|норвегия|осло/i, 'NO', 'Норвегия'],
  [/\b(denmark|dk|copenhagen)\b|дания|копенгаген/i, 'DK', 'Дания'],
  [/\b(australia|au|sydney|melbourne)\b|австралия|сидней/i, 'AU', 'Австралия'],
  [/\b(brazil|br|sao paulo)\b|бразилия/i, 'BR', 'Бразилия'],
  [/\b(romania|ro|bucharest)\b|румыния|бухарест/i, 'RO', 'Румыния'],
  [/\b(bulgaria|bg|sofia)\b|болгария|софия/i, 'BG', 'Болгария'],
  [/\b(hungary|hu|budapest)\b|венгрия|будапешт/i, 'HU', 'Венгрия'],
  [/\b(moldova|md|chisinau)\b|молдова|кишинев/i, 'MD', 'Молдова'],
  [/\b(israel|il|tel aviv)\b|израиль|тель-авив/i, 'IL', 'Израиль'],
  [/\b(ireland|ie|dublin)\b|ирландия|дублин/i, 'IE', 'Ирландия'],
  [/\b(portugal|pt|lisbon)\b|португалия|лиссабон/i, 'PT', 'Португалия'],
  [/\b(belgium|be|brussels)\b|бельгия|брюссель/i, 'BE', 'Бельгия'],
  [/\b(vietnam|vn|hanoi)\b|вьетнам/i, 'VN', 'Вьетнам'],
  [/\b(indonesia|id|jakarta)\b|индонезия/i, 'ID', 'Индонезия'],
  [/\b(argentina|ar)\b|аргентина/i, 'AR', 'Аргентина'],
  [/\b(mexico|mx)\b|мексика/i, 'MX', 'Мексика'],
  [/\b(taiwan|tw|taipei)\b|тайвань/i, 'TW', 'Тайвань'],
];

const REGIONAL_RE = /[\u{1F1E6}-\u{1F1FF}]{2}/gu;

export function parseCountryFromName(rawName: string): CountryInfo {
  const name = (rawName || '').trim();
  if (!name) {
    return { code: '', cleanName: '' };
  }

  let detectedCode = '';
  const matches = name.match(REGIONAL_RE);
  if (matches && matches.length > 0) {
    const pair = Array.from(matches[0]);
    if (pair.length === 2) {
      const c1 = pair[0].codePointAt(0)! - 0x1f1e6 + 65;
      const c2 = pair[1].codePointAt(0)! - 0x1f1e6 + 65;
      if (c1 >= 65 && c1 <= 90 && c2 >= 65 && c2 <= 90) {
        detectedCode = String.fromCharCode(c1, c2);
      }
    }
  }

  const cleanName = name.replace(REGIONAL_RE, '').replace(/\s{2,}/g, ' ').trim() || name;

  let label: string | undefined;
  for (const [re, code, ruLabel] of KEYWORD_TO_CODE) {
    if (re.test(cleanName)) {
      if (!detectedCode) detectedCode = code;
      label = ruLabel;
      break;
    }
  }

  return {
    code: detectedCode,
    cleanName,
    label,
  };
}
