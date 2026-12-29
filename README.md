# Terraform Provider for App Store Connect

This repository is a [Terraform](https://www.terraform.io) provider for managing Apple developer account resources through the [App Store Connect](https://appstoreconnect.apple.com) API.

It aims to cover all of these resources, including users, devices, certificates, profiles and identifiers. Not all of them are implemented yet: see [Usage](#usage) for those that are.

This project is [available on the Terraform Registry](https://registry.terraform.io/providers/Oliver-Binns/appstore/latest).

## Usage

### Provider

Start by declaring an App Store provider.

This should contain:
- Your App Store Connect **Issuer ID**. This is a unique identifier for your App Store Connect API key, which can be found in the [Users and Access](https://appstoreconnect.apple.com/access/api) section of App Store Connect.
- Your App Store Connect **Key ID**. This is the identifier of the API key you generated in App Store Connect.
- Your App Store Connect **Private Key**. This is the contents of the `.p8` private key file you downloaded when creating the API key. You should provide this as a string containing the contents of the file.

```tf
provider "appstoreconnect" {
  issuer_id = "4389f85c-98c6-4023-ab25-8154fcd9460d"
  key_id = "A1234B5678"
  private_key = file("private_api_key.p8")
}
```

### Managing users

You can manage App Store Connect users as a Terraform resource (`appstoreconnect_user`).

Each user requires:
- **first_name**: The user's given name.
- **last_name**: The user's family name or surname.
- **email**: The user's email address, used for login and notifications.
- **all_apps_visible**: Boolean flag specifying if the user has access to all apps in the account.
- **provisioning_allowed**: Boolean flag indicating if the user can access Certificates, Identifiers & Profiles.

```tf
resource "appstoreconnect_user" "example" {
  first_name = "Oliver"
  last_name = "Binns"

  email = "mail@oliverbinns.co.uk"

  roles = ["MARKETING"]

  all_apps_visible = true
  provisioning_allowed = true
}
```

### App specific permissions

Instead of granting access to every app, set `all_apps_visible = false` and list the apps the user may see in **visible_apps** (a set of App Store Connect app IDs).

`visible_apps` must not be set when `all_apps_visible` is `true`; in that case it is stored as null in state.

```tf
resource "appstoreconnect_user" "limited" {
  first_name = "Oliver"
  last_name = "Binns"

  email = "mail@oliverbinns.co.uk"

  roles = ["DEVELOPER"]

  all_apps_visible = false
  visible_apps = ["1234567890", "0987654321"]
  provisioning_allowed = false
}
```

### Managing devices

You can register devices as a Terraform resource (`appstoreconnect_device`).

- **name** (required): The name of the device.
- **udid** (required): The device's unique device identifier (UDID).
- **platform** (required): The platform of the device, e.g. `IOS` or `MAC_OS`.
- **status** (optional): `ENABLED` or `DISABLED`.

`id`, `device_class` and `model` are read-only and set by Apple.

```tf
resource "appstoreconnect_device" "example" {
  name = "Oliver's iPhone"
  udid = "00008030-001234567890002E"
  platform = "IOS"
}
```

### Managing bundle IDs

You can register bundle IDs as a Terraform resource (`appstoreconnect_bundle_id`).

- **identifier** (required): The bundle ID string, e.g. `com.example.app`. Immutable after creation. Casing is ignored, so changing only the casing does not replace the bundle ID.
- **name** (required): The name of the bundle ID. May only contain letters, numbers, spaces and `.`, `-`, `'`, and must not start or end with a space.

`id`, `platform` and `seed_id` (the App ID Prefix, normally your team ID) are read-only and set by Apple. App Store Connect stores every new bundle ID as `UNIVERSAL`, so `platform` is not configurable. Existing bundle IDs can be imported by identifier string.

```tf
resource "appstoreconnect_bundle_id" "example" {
  identifier = "com.example.myapp"
  name       = "My App"
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Pull request titles must follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), as they decide the next release version.

### Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.26

### Developing the provider

```shell
make install    # build the provider and install it in $GOPATH/bin
make test       # run unit tests
make lint       # run golangci-lint
make generate   # update docs
```

### Acceptance tests

Acceptance tests create and change resources in a real App Store Connect account. To run them, set `TF_VAR_issuer_id`, `TF_VAR_key_id` and `TF_VAR_private_key`, then run:

```shell
make testacc
```
