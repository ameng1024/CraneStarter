import { AppContainer } from 'common';

export function accentColor(): Resource {
  const key = AppContainer.get().settings.accent;
  return key === 'green' ? $r('app.color.accent_green') :
    (key === 'red' ? $r('app.color.accent_red') : $r('app.color.accent'));
}
