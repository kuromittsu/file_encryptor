# !! INFO !!

This repository has been archived, use [Flencdec](https://github.com/kuromittsu/flencdec) for newer versions.

# File Encryptor

## Usage

### Encrypt

| Required flag(s)     |
| -------------------- |
| **key** \| **input** |

read [flags](#flags).

Make the input file into a encrypted version with the key.

Minimal usage :

```shell
encrypt -key="defaultvalue32bytes0000000000000" -input="C:/Temp/examples/files/file_pdf.pdf"
```

this command will encrypt file named `file_pdf.pdf` then put into `C:/Temp/examples/files/[here]` **will replace file `file_pdf.pdf` from input with encrypted version**

Custom usage :

```shell
encrypt -key="defaultvalue32bytes0000000000000" -input="C:/Temp/examples/files/file_pdf.pdf" -output="C:Temp/examples/result_files/" -filename="encrypted_pdf" -ext="enc" -del
```

this command will encrypt file named `file_pdf.pdf` to `encrypted_pdf.enc` then put into `C:Temp/examples/result_files/[here]` and delete `file_pdf.pdf` after process success

### Decrypt

| Required flag(s)                |
| ------------------------------- |
| **key** \| **input** \| **ext** |

read [flags](#flags).

Make the input file into a decrypted version with the key but make sure the key is the same as the key when encrypting.

Minimal usage :

```shell
decrypt -key="defaultvalue32bytes0000000000000" -input="C:/Temp/examples/files/result_pdf.enc" -ext="pdf"
```

this command will decrypt file from `result_pdf.enc` to `result_pdf.pdf` then put into `C:/Temp/examples/files/[here]`

Custom usage :

```shell
decrypt -key="defaultvalue32bytes0000000000000" -input="C:/Temp/examples/result_files/encrypted_pdf.enc" -output="C:Temp/examples/files/" -filename="decrypted_pdf" -ext="pdf" -del
```

this command will decrypt file from `encrypted_pdf.enc` to `decrypted_pdf.pdf` then put into `C:Temp/examples/files/[here]` and delete `encrypted_pdf.enc` after process success

## Flags

| Name                  | Use            | Type    | Default Value                        | Description                                                                                                                   |
| --------------------- | -------------- | ------- | ------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------- |
| encrypt / decrypt key | `-key=""`      | string  | `"defaultvalue32bytes0000000000000"` | key for encrypt and decrypt **(length must either 16 / 24 / 32)**                                                             |
| input path            | `-input=""`    | string  | `""`                                 | path to file want to encrypt or decrypt                                                                                       |
| output path           | `-output=""`   | string  | `""`                                 | output folder with or without trailing slash (path to folder **WITHOUT file name and extension**)                             |
| output file name      | `-filename=""` | string  | same to input file 'filename'        | output file name if not specified will use same file name from input                                                          |
| output file extension | `-ext=""`      | string  | same to input file extension         | output file extension, if not specified will use same file extension from input **(REQUIRED in decrypt and WITHOUT dot (.))** |
| delete old file       | `-del`         | boolean | false                                | if specified will delete old file (file from input)                                                                           |
