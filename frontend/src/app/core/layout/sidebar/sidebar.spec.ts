import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter, Router } from '@angular/router';
import { of, throwError } from 'rxjs';

import { Sidebar } from './sidebar';
import { AuthService } from '../../auth/auth.service';
import { AppUpdateService, UpdateCheckResult } from '../../platform/app-update.service';
import { ToastService } from '../../../shared/services/toast.service';
import { ServerConfigService } from '../../server/server-config.service';

describe('Sidebar', () => {
  let component: Sidebar;
  let fixture: ComponentFixture<Sidebar>;
  let authService: {
    logout: ReturnType<typeof vi.fn>;
    isLoggedIn: ReturnType<typeof signal<boolean>>;
  };
  let serverConfig: {
    isNative: boolean;
    serverUrl: ReturnType<typeof signal<string | null>>;
    disconnect: ReturnType<typeof vi.fn>;
  };
  let updates: {
    isNative: boolean;
    currentVersion: ReturnType<typeof signal<string | null>>;
    checking: ReturnType<typeof signal<boolean>>;
    downloading: ReturnType<typeof signal<boolean>>;
    download: ReturnType<typeof signal<{ status: string; progress?: number }>>;
    installing: ReturnType<typeof signal<boolean>>;
    installUpdate: ReturnType<typeof vi.fn>;
    loadCurrentVersion: ReturnType<typeof vi.fn>;
    checkForUpdate: ReturnType<typeof vi.fn>;
    openDownload: ReturnType<typeof vi.fn>;
  };
  let toast: ToastService;
  let router: Router;

  async function create(isNative: boolean) {
    authService = { logout: vi.fn().mockReturnValue(of({})), isLoggedIn: signal(true) };
    serverConfig = {
      isNative,
      serverUrl: signal<string | null>(isNative ? 'https://cassandra.midominio.com' : null),
      disconnect: vi.fn(),
    };
    updates = {
      isNative,
      currentVersion: signal<string | null>(isNative ? '0.2.1' : null),
      checking: signal(false),
      downloading: signal(false),
      download: signal({ status: 'idle' }),
      installing: signal(false),
      installUpdate: vi.fn(),
      loadCurrentVersion: vi.fn().mockResolvedValue(undefined),
      checkForUpdate: vi.fn(),
      openDownload: vi.fn(),
    };

    await TestBed.configureTestingModule({
      imports: [Sidebar],
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: authService },
        { provide: AppUpdateService, useValue: updates },
        { provide: ServerConfigService, useValue: serverConfig },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(Sidebar);
    component = fixture.componentInstance;
    router = TestBed.inject(Router);
    toast = TestBed.inject(ToastService);
    vi.spyOn(router, 'navigate').mockResolvedValue(true);
    await fixture.whenStable();
  }

  const updateButton = () =>
    Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('button')).find((b) =>
      /actualizaciones|Buscando/.test(b.textContent ?? ''),
    );
  const checkForUpdates = () =>
    (component as unknown as { checkForUpdates: () => Promise<void> }).checkForUpdates();

  describe('en la web', () => {
    beforeEach(() => create(false));

    it('should create', () => {
      expect(component).toBeTruthy();
    });

    it('opens settings and closes the mobile menu', () => {
      component.sidebar.open();
      const link = (fixture.nativeElement as HTMLElement).querySelector<HTMLAnchorElement>(
        'a[href="/configuracion"]',
      );
      expect(link?.textContent).toContain('Configuración');
      expect((fixture.nativeElement as HTMLElement).querySelector('a[href="/docs"]')).toBeNull();
      link!.dispatchEvent(new MouseEvent('click', { ctrlKey: true }));
      expect(component.sidebar.isOpen()).toBe(false);
    });

    it('renders independent CRM and Bitácora links and closes the mobile menu on click', () => {
      const el = fixture.nativeElement as HTMLElement;
      const crmLink = el.querySelector<HTMLAnchorElement>('a[href="/crm"]');
      const bitacoraLink = el.querySelector<HTMLAnchorElement>('a[href="/bitacora"]');
      expect(crmLink?.textContent).toContain('CRM');
      expect(bitacoraLink?.textContent).toContain('Bitácora');

      component.sidebar.open();
      bitacoraLink!.dispatchEvent(new MouseEvent('click', { ctrlKey: true }));
      expect(component.sidebar.isOpen()).toBe(false);
    });

    it('should navigate to /login after a successful logout', () => {
      (component as unknown as { chau: () => void }).chau();
      expect(authService.logout).toHaveBeenCalled();
      expect(router.navigate).toHaveBeenCalledWith(['/login']);
    });

    it('should navigate to /login even if logout fails', () => {
      vi.spyOn(console, 'log').mockImplementation(() => {});
      authService.logout.mockReturnValue(throwError(() => new Error('boom')));
      (component as unknown as { chau: () => void }).chau();
      expect(router.navigate).toHaveBeenCalledWith(['/login']);
    });

    it('should not show the update button nor the server', () => {
      expect(updateButton()).toBeUndefined();
      expect((fixture.nativeElement as HTMLElement).textContent).not.toContain('Cambiar servidor');
    });
  });

  describe('en la app Android', () => {
    beforeEach(() => create(true));

    it('should show the update button with the installed version', () => {
      expect(updates.loadCurrentVersion).toHaveBeenCalled();
      expect(updateButton()?.textContent).toContain('Buscar actualizaciones');
      expect(updateButton()?.textContent).toContain('v0.2.1');
    });

    it('should disable the button while checking', async () => {
      updates.checking.set(true);
      await fixture.whenStable();
      expect(updateButton()?.disabled).toBe(true);
      expect(updateButton()?.textContent).toContain('Buscando...');
    });

    it('should show native progress and prevent another update check during download', async () => {
      updates.downloading.set(true);
      updates.download.set({ status: 'downloading', progress: 42 });
      await fixture.whenStable();
      expect(updateButton()?.disabled).toBe(true);
      expect(
        (fixture.nativeElement as HTMLElement).querySelector('[role="status"]')?.textContent,
      ).toContain('42 %');
      updates.download.set({ status: 'paused', progress: 42 });
      await fixture.whenStable();
      expect((fixture.nativeElement as HTMLElement).textContent).toContain('Descarga en pausa');
    });

    it('should let the user open the installer again after cancelling it', async () => {
      updates.download.set({ status: 'ready' });
      await fixture.whenStable();
      const button = Array.from(
        (fixture.nativeElement as HTMLElement).querySelectorAll('button'),
      ).find((b) => b.textContent?.includes('Instalar actualización'));
      expect(button).toBeDefined();
      button!.click();
      expect(updates.installUpdate).toHaveBeenCalledOnce();
      updates.installing.set(true);
      await fixture.whenStable();
      expect(button!.disabled).toBe(true);
    });

    it('should offer the download when there is a new version', async () => {
      const result: UpdateCheckResult = {
        status: 'available',
        current: '0.2.1',
        latest: 'v0.2.2',
        downloadUrl: 'https://example.test/cassandra.apk',
      };
      updates.checkForUpdate.mockResolvedValue(result);

      updateButton()?.click();
      await vi.waitFor(() => expect(toast.toasts().length).toBe(1));

      const [shown] = toast.toasts();
      expect(shown.title).toBe('Nueva versión v0.2.2 disponible');
      expect(shown.message).toContain('v0.2.1');
      expect(shown.duration).toBe(0);
      shown.action?.onClick();
      expect(updates.openDownload).toHaveBeenCalledWith('https://example.test/cassandra.apk');
    });

    it('should confirm when the app is up to date', async () => {
      updates.checkForUpdate.mockResolvedValue({ status: 'up-to-date', current: '0.2.1' });
      await checkForUpdates();
      expect(toast.toasts()[0]).toMatchObject({
        type: 'success',
        message: 'Tienes la última versión (v0.2.1).',
      });
    });

    it('should show the connected server', () => {
      expect((fixture.nativeElement as HTMLElement).textContent).toContain(
        'https://cassandra.midominio.com',
      );
    });

    it.each([
      ['el logout funciona', () => of({})],
      ['el servidor anterior no responde', () => throwError(() => new Error('offline'))],
    ])('Cambiar servidor cierra la sesión y vuelve a /servidor cuando %s', (_, logout) => {
      authService.logout.mockImplementation(logout);
      const button = Array.from(
        (fixture.nativeElement as HTMLElement).querySelectorAll('button'),
      ).find((b) => b.textContent?.trim() === 'Cambiar servidor');
      button!.click();

      expect(authService.logout).toHaveBeenCalled();
      expect(authService.isLoggedIn()).toBe(false);
      expect(serverConfig.disconnect).toHaveBeenCalled();
      expect(router.navigate).toHaveBeenCalledWith(['/servidor']);
    });

    it('should show an error toast if the check fails', async () => {
      updates.checkForUpdate.mockResolvedValue({ status: 'error' });
      await checkForUpdates();
      expect(toast.toasts()[0].type).toBe('error');
    });
  });
});
